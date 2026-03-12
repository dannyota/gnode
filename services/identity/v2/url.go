package v2

import (
	"danny.vn/gnode/client"
)

func getAccessTokenURL(sc *client.ServiceClient) string {
	return sc.ServiceURL("auth", "token")
}
