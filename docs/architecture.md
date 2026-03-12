# SDK Architecture

## 1. Overview

gnode is a multi-layered Go SDK for VNG Cloud services, built on Go's `net/http`
stdlib with zero external dependencies. The SDK provides typed clients for compute,
networking, storage, load balancing, DNS, and identity services exposed by VNG
Cloud's REST APIs.

- **Module path:** `danny.vn/gnode`
- **Go version:** 1.24
- **Source files:** 194 `.go` files, ~20.4 k LOC

## 2. Package Map

```
gnode/
├── greennode.go                SDK entry point — Config, Client, NewClient()
├── endpoints.go                Default endpoint resolution from Region + auth method
├── auth/                       IAM user auth (PKCE + TOTP) and TOTP providers
├── client/                     Low-level HTTP client, ServiceClient, request builder
├── option/                     ClientOption functional options (WithHTTPClient, etc.)
├── sdkerror/                   Error codes, categories, classifier registry
├── types/                      Shared types (Tag helpers)
├── services/                   Per-service business logic (9 services, versioned)
│   ├── common/                 Shared helpers (StructToMap, Paging)
│   ├── compute/                Server lifecycle, floating IPs, server groups, images
│   ├── dns/                    Hosted zones, DNS records
│   ├── glb/                    Global load balancer pools, listeners, health checks
│   ├── identity/               OAuth2 token acquisition
│   ├── loadbalancer/           Load balancers, listeners, pools, policies, certs
│   │   ├── v2/                 Standard load balancers
│   │   └── intervpc/           Inter-VPC load balancers
│   ├── network/                VPCs, subnets, security groups, endpoints
│   ├── portal/                 Portal info, project listing, zones
│   ├── server/                 System tags (v1)
│   └── volume/                 Block volumes, snapshots, volume types
└── test/                       Integration tests
```

## 3. Layered Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  User Code                                                  │
│  client.Compute.CreateServer(ctx, req)                      │
└──────────────────────────┬──────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────┐
│  1. Client               greennode.go                       │
│     Config, flat service fields, auth wiring                │
└──────────────────────────┬──────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────┐
│  2. Service              services/*/v*/                      │
│     Request building, URL construction, error enrichment    │
└──────────────────────────┬──────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────┐
│  3. HTTP Client          client/                             │
│     Token management, retry, reauth, request execution      │
└──────────────────────────┬──────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────┐
│  4. API                  *.vngcloud.vn REST endpoints        │
└─────────────────────────────────────────────────────────────┘
```

**Data flows down** through these layers on every SDK call. Responses flow back
up, converted from raw JSON into domain entities at the service layer.

## 4. Authentication

The SDK supports two authentication methods, selected by `Config` fields.

### 4a. Client Credentials (service accounts)

Set `ClientID` + `ClientSecret` in Config. Uses `IAMOauth2` auth option.

1. `POST {iam_endpoint}/v2/auth/token` with HTTP Basic auth
   (`base64(clientId:clientSecret)`)
2. Response contains `access_token` and `expires_in` (seconds)
3. Token stored in `httpClient` as `Token{AccessToken, ExpiresAt}`

Implementation:
- Token request: `services/identity/v2/identity_request.go`
- URL builder: `services/identity/v2/url.go`
- Response conversion: `services/identity/v2/identity_response.go`
- Token type: `client/auth.go`

### 4b. IAM User Auth (username/password + optional TOTP)

Set `IAMAuth` in Config with an `*auth.IAMUserAuth`. Uses `IAMUserOauth2` auth option.

1. Generate PKCE verifier/challenge
2. GET login page at `signin.vngcloud.vn`, extract CSRF token
3. POST username/password credentials
4. If 2FA required (redirect to `/ap/auth/iam/google`):
   - GET 2FA page, extract CSRF
   - Call `TOTPProvider.GetCode()` for the code
   - POST TOTP code
5. Extract authorization code from final redirect URL
6. POST token exchange to dashboard API with Basic auth (dashboard client ID)
7. Return `accessToken` and computed `expiresAt`

Implementation:
- Auth flow: `auth/iam_user.go`
- TOTP providers: `auth/totp.go` (`TOTPProvider` interface, `TOTPFunc` adapter, `SecretTOTP`)
- Wiring: `iamUserReauthFunc()` in `greennode.go`

### Default Endpoints from Region

`resolveEndpoints()` in `endpoints.go` fills empty endpoint fields based on
`Config.Region` and the auth method. IAM user auth uses different gateway URLs
(e.g. `iam-vserver-gateway` vs `vserver-gateway`) for VServer and VLB. Explicit
endpoint fields always override the defaults.

### Token Refresh

Two refresh strategies run automatically:

| Strategy | Trigger | Mechanism |
|----------|---------|-----------|
| **Proactive** | Token expires within 30 seconds | `NeedsReauth()` in `client/auth.go` checks `time.Until(expiresAt) < 30*time.Second` before every request |
| **Reactive** | HTTP 401 response | `handleUnauthorized()` in `client/http.go` triggers reauth then retries the original request |

### Concurrency Safety

Token access is protected by `sync.RWMutex` (`httpClient.mut`). A separate
`reauthlock` struct with a `reauthFuture` (channel-based future) prevents
thundering-herd reauth — the first goroutine to request a refresh creates a
future; concurrent goroutines block on `future.done` and reuse the result.

Key fields in `HTTPClient` (`client/http.go`):

```
mut       *sync.RWMutex   — guards token and defaultHeaders
reauthmut *reauthlock      — serializes token refresh
  └─ ongoing *reauthFuture
       ├─ done chan struct{}
       └─ err  error
```

## 5. Request Lifecycle

End-to-end trace of `client.Compute.CreateServer(ctx, req)`:

```
Step  Layer        Code path
────  ───────────  ──────────────────────────────────────────────
 1    Client       greennode.go — client.Compute is *ComputeServiceV2
 2    Service      services/compute/v2/server.go — CreateServer(ctx, opts)
 2a     URL        services/compute/v2/url.go — builds {endpoint}/v2/{projectId}/servers
 2b     Request    client/request.go — NewRequest().WithJSONBody(opts).WithOkCodes(202)...
 2c     Dispatch   service calls s.Client.Post(ctx, url, req)
 3    HTTP Client  client/service_client.go — Post() delegates to httpClient.DoRequest(ctx, ...)
 4    HTTP Client  client/http.go — DoRequest(ctx, ...):
 4a     Prepare      prepareRequest(ctx, ...) — set headers, marshal body
 4b     Auth         needsReauth() → reauthenticate(ctx) if token is nil/expiring
 4c     Execute      doWithRetry() — net/http call with retry loop
 4d     Handle       handleResponse() → handleStatusCode()
 4e     Retry        401 → handleUnauthorized(ctx, ...) → reauthenticate(ctx) → retry
 5    Response     JSON unmarshaled into entity struct; error enriched via SdkErrorHandler
```

## 6. Error Handling

### SdkError

`*SdkError` (`sdkerror/sdk_error.go`) provides:
- Error code queries: `IsError(code)`, `IsCategory(cat)`
- Builder methods: `WithErrorCode()`, `WithMessage()`, `WithParameters()`
- Getters: `ErrorCode()`, `GetMessage()`, `Parameters()`
- Standard `error` interface: `Error()`, `Unwrap()`, `Is()`

### Classifier Registry

Error classification uses a table-driven registry (`sdkerror/classifier.go`).
Each `ErrorCode` registers a `classifier` struct with a match function (string
contains, regex, error-code comparison) and optional category/message format.

`SdkErrorHandler` (`sdkerror/common.go`) takes error codes as variadic
arguments and iterates them against the registry:

```go
sdkerror.SdkErrorHandler(sdkErr, errResp,
    sdkerror.EcVServerSubnetNotFound,
    sdkerror.EcVServerImageNotFound,
    sdkerror.EcVServerServerExceedQuota,
    // ...more error codes
)
```

The first matching classifier sets the error code, message, and optional category.

### Error Enrichment

At the service layer, errors are enriched with context:

```go
return nil, sdkerror.SdkErrorHandler(sdkErr, errResp,
    sdkerror.EcVServerServerNotFound,
    sdkerror.EcVServerVolumeInProcess).
    WithParameters(common.StructToMap(opts)).
    WithKVparameters("projectId", s.getProjectID()).
    AppendCategories(sdkerror.ErrCatVServer)
```

### Counts

- **101 error codes** defined in `sdkerror/error_codes.go`
- **10 error categories** in `sdkerror/categories.go`
- Classifier registration files: `server.go`, `volume.go`, `load_balancer.go`,
  `network.go`, `secgroup.go`, `secgroup_rule.go`, `snapshot.go`, `endpoint.go`,
  `identity.go`, `virtual_address.go`, `volume_type.go`, `common.go`

## 7. Key Design Patterns

### Flat Config + Functional Options
`NewClient(ctx, Config, ...option.ClientOption)` takes a flat `Config` struct
for required settings and optional `ClientOption` functions for HTTP-level
customization (`WithHTTPClient`, `WithTransport`, `WithUserAgent`).

### Version Multiplexing
`NewClient()` creates per-version `ServiceClient` instances with versioned endpoint
suffixes (`endpoint + "v1"`, `endpoint + "v2"`). Each service struct receives the
`ServiceClient` for its API version. The `Client` struct exposes primary services
(latest version) as top-level fields and legacy versions as secondary fields
(`ComputeV1`, `VolumeV1`, `PortalV1`, `NetworkV1`).

### Entity Types in Service Packages
Domain types live alongside their service logic in `services/*/v*/types.go`.
API responses are unmarshaled into `*Response` structs, then converted to domain
types via `ToEntity*()` methods (e.g., `CreateServerResponse.ToEntityServer()`).
This keeps API wire format separate from the public domain model.

### URL Helpers
Each service version has a `url.go` file with functions that build endpoint paths
from a `ServiceClient` (e.g., `createServerURL(s.Client)` →
`{endpoint}/v2/{projectId}/servers`).

### Shared Commons
`services/common/` provides `StructToMap()` (generic struct-to-map conversion for
error parameter enrichment) and the `Paging` embedded type for paginated request
structs.

### Table-Driven Error Classification
Error codes are registered in `init()` functions with match functions (string
contains, regex, error-code comparison). `SdkErrorHandler` iterates the
caller-provided error codes against the classifier registry, stopping at the
first match.

## 8. Service Catalog

| Service | Package | Versions | Purpose |
|---------|---------|----------|---------|
| **Compute** | `services/compute` | v1, v2 | Server lifecycle, floating IPs, server groups, OS/GPU/user images |
| **Volume** | `services/volume` | v1, v2 | Block volumes, snapshots, volume types |
| **Network** | `services/network` | v1, v2 | VPCs, subnets, security groups, endpoints, virtual addresses, peering, interconnects |
| **Load Balancer** | `services/loadbalancer` | v2, intervpc | Load balancers, listeners, pools, policies, certificates |
| **GLB** | `services/glb` | v1 | Global load balancer pools, listeners, health checks |
| **DNS** | `services/dns` | v1 | Hosted zones, DNS records |
| **Identity** | `services/identity` | v2 | OAuth2 token acquisition |
| **Portal** | `services/portal` | v1, v2 | Portal info, project listing, zones |
| **Server** | `services/server` | v1 | System tags |

### Client Service Wiring

`NewClient()` in `greennode.go` wires each API endpoint to its services:

| Endpoint | Version suffixes | Services |
|----------|-----------------|----------|
| **IAM** | v2 | Identity |
| **VServer** | v1, v2 | Compute, Volume, Portal, Network (v2) |
| **VLB** | v2 | Load Balancer |
| **VNetwork** | vnetwork/v1 | Network (v1) |
| **GLB** | v1 | GLB |
| **DNS** | v1 | DNS |
