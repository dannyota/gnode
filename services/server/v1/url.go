package v1

import "danny.vn/gnode/client"

func createSystemTagURL(sc *client.ServiceClient) string {
	return sc.ServiceURL(
		sc.ProjectID,
		"tags")
}
