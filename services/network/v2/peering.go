package v2

import (
	"context"

	"danny.vn/gnode/client"
	sdkerror "danny.vn/gnode/sdkerror"
	"danny.vn/gnode/services/common"
)

func (s *NetworkServiceV2) ListPeerings(ctx context.Context, opts *ListPeeringsRequest) (*ListPeerings, error) {
	url := listPeeringsURL(s.Client, opts)
	resp := new(ListPeeringsResponse)
	errResp := sdkerror.NewErrorResponse(sdkerror.NormalErrorType)
	req := client.NewRequest().
		WithOKCodes(200).
		WithJSONResponse(resp).
		WithJSONError(errResp)

	if _, sdkErr := s.Client.Get(ctx, url, req); sdkErr != nil {
		return nil, sdkerror.SdkErrorHandler(sdkErr, errResp).
			WithParameters(common.StructToMap(opts)).
			WithKVparameters("projectId", s.Client.ProjectID)
	}

	return resp.ToEntityListPeerings(), nil
}
