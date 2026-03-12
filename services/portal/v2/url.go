package v2

import "danny.vn/gnode/client"

func listRegionsURL(sc *client.ServiceClient) string {
	return sc.ServiceURL(
		sc.ProjectID,
		"region")
}

func listAllQuotaUsedURL(sc *client.ServiceClient) string {
	return sc.ServiceURL(
		sc.ProjectID,
		"quotas",
		"quotaUsed")
}
