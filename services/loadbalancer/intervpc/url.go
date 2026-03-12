package intervpc

import "danny.vn/gnode/client"

func createLoadBalancerURL(sc *client.ServiceClient) string {
	return sc.ServiceURL("loadBalancers")
}
