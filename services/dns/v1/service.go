package v1

import "danny.vn/gnode/client"

type VDnsServiceV1 struct {
	Client *client.ServiceClient
}

type VDnsServiceInternal struct {
	Client *client.ServiceClient
}
