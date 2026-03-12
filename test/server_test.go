//go:build integration

package test

import (
	"context"
	"errors"
	"testing"

	"danny.vn/gnode/sdkerror"
	computev2 "danny.vn/gnode/services/compute/v2"
)

func TestCreateServerFailed(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewCreateServerRequest(
		"test-server",
		"img-b5bf635e-0456-4765-b493-31d5fcfc05aa",
		"flav-3929c073-9da9-486f-a96f-9282dbb8d83f",
		"vtype-61c3fc5b-f4e9-45b4-8957-8aa7b6029018",
		30,
	)
	opt.NetworkID = "net-4f35f173-e0fe-4202-9c2b-5121b558bcd2"
	opt.SubnetID = "sub-1f98ff1e-2e36-4a40-a0f4-4eadfeb1ea63"
	server, sdkerr := vngcloud.Compute.CreateServer(context.Background(), opt)
	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	if server != nil {
		t.Fatalf("Expect nil but got %v", server)
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestCreateServerSuccess(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewCreateServerRequest(
		"test-server-tags",
		"img-b5bf635e-0456-4765-b493-31d5fcfc05aa",
		"flav-3929c073-9da9-486f-a96f-9282dbb8d83f",
		"vtype-61c3fc5b-f4e9-45b4-8957-8aa7b6029018",
		30,
	)
	opt.Tags = computev2.NewServerTags("test-key", "test-value", "owner", "sdk-test")
	opt.NetworkID = "net-4f35f173-e0fe-4202-9c2b-5121b558bcd3"
	opt.SubnetID = "sub-1f98ff1e-2e36-4a40-a0f4-4eadfeb1ea63"
	server, sdkerr := vngcloud.Compute.CreateServer(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	if server == nil {
		t.Fatalf("Expect not nil but got nil")
	}

	t.Log("Result: ", server)
	t.Log("PASS")
}

func TestGetServerByIDFailure(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewGetServerByIDRequest("server-1")
	server, sdkerr := vngcloud.Compute.GetServerByID(context.Background(), opt)
	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	if server != nil {
		t.Fatalf("Expect nil but got %v", server)
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestGetServerByIDSuccess(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewGetServerByIDRequest(getValueOfEnv("SERVER_ID"))
	server, sdkerr := vngcloud.Compute.GetServerByID(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	if server == nil {
		t.Fatalf("Expect not nil but got nil")
	}

	t.Log("Result: ", server)
	t.Log("PASS")
}

func TestDeleteServerByIDFailure(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewDeleteServerByIDRequest("this-is-fake-id")
	sdkerr := vngcloud.Compute.DeleteServerByID(context.Background(), opt)

	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestDeleteServerByIDSuccess(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewDeleteServerByIDRequest(getValueOfEnv("DELETE_SERVER_ID"))
	sdkerr := vngcloud.Compute.DeleteServerByID(context.Background(), opt)

	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Log("PASS")
}

func TestDeleteServerByIDSuccess2(t *testing.T) {
	vngcloud := customerSdkConfig()
	opt := computev2.NewDeleteServerByIDRequest("ins-b40e3911-c524-47e1-a58f-d12efcb0ad66")
	sdkerr := vngcloud.Compute.DeleteServerByID(context.Background(), opt)

	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Log("PASS")
}

func TestUpdateServerSecgroupsByServerIDFailure(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewUpdateServerSecgroupsRequest("this-is-fake-id")
	server, sdkerr := vngcloud.Compute.UpdateServerSecgroupsByServerID(context.Background(), opt)

	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	if server != nil {
		t.Fatalf("Expect nil but got %v", server)
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestUpdateServerSecgroupsByServerIDFailure2(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewUpdateServerSecgroupsRequest(getValueOfEnv("SERVER_ID"),
		"secg-93c6c259-0ec7-4905-a232-fe5dccb6674c",
		"this-is-fake-secgroup-id")
	server, sdkerr := vngcloud.Compute.UpdateServerSecgroupsByServerID(context.Background(), opt)

	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	if server != nil {
		t.Fatalf("Expect nil but got %v", server)
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestUpdateServerSecgroupsByServerIDSuccess(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewUpdateServerSecgroupsRequest(getValueOfEnv("SERVER_ID"),
		"secg-93c6c259-0ec7-4905-a232-fe5dccb6674c")
	server, sdkerr := vngcloud.Compute.UpdateServerSecgroupsByServerID(context.Background(), opt)

	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	if server == nil {
		t.Fatalf("Expect not nil but got nil")
	}

	t.Log("Result: ", server)
	t.Log("PASS")
}

func TestCreateServerWithAutoRenew(t *testing.T) {
	vngcloud := validServiceAccountSdkConfig()
	opt := computev2.NewCreateServerRequest(
		"test-server-auto-renew-4",
		"img-108b3a77-ab58-4000-9b3e-190d0b4b07fc",
		"flav-3929c073-9da9-486f-a96f-9282dbb8d83f",
		"vtype-61c3fc5b-f4e9-45b4-8957-8aa7b6029018",
		30)
	opt.NetworkID = "net-dae83c7a-f837-4227-bcfa-ec0755549724"
	opt.SubnetID = "sub-f7770744-6aa4-4292-9ff9-b43b44716ede"
	opt.Tags = computev2.NewServerTags("test-key", "test-value", "owner", "sdk-test")
	opt.AutoRenew = false
	opt.Type = "VKS"
	opt.Product = "VKS"
	opt.IsPoc = false

	server, sdkerr := vngcloud.Compute.CreateServer(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	if server == nil {
		t.Fatalf("Expect not nil but got nil")
	}

	t.Log("Result: ", server)
	t.Log("PASS")
}

func TestAttachVolumeFailure(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewAttachBlockVolumeRequest("this-is-fake-server-id", "vol-a9484a51-243b-4217-81d4-9f55a7ad426d")
	sdkerr := vngcloud.Compute.AttachBlockVolume(context.Background(), opt)

	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestAttachVolumeSuccess(t *testing.T) {
	// VOLUME vol-3aced398-5f8e-4040-84aa-7309a5c5b365 is IN-PROCESS"
	// volumeID="vol-3aced398-5f8e-4040-84aa-7309a5c5b365" nodeID="ins-869ad034-60c1-4f39-bb41-fcdf6b3d4bd4"
	vngcloud := validSdkConfig()
	opt := computev2.NewAttachBlockVolumeRequest(
		"ins-869ad034-60c2-4f39-bb41-fcdf6b3d4bd4",
		"vol-3aced398-5f8e-4040-84aa-7309a5c5b365")
	sdkerr := vngcloud.Compute.AttachBlockVolume(context.Background(), opt)

	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Log("PASS")
}

func TestDetachVolumeSuccess(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewDetachBlockVolumeRequest(
		"ins-c7acd1d3-376c-xxxx-a4bd-27dd87b72a83",
		"vol-17dc6df0-43d3-4ad2-be88-69ddaef2f146")
	sdkerr := vngcloud.Compute.DetachBlockVolume(context.Background(), opt)

	if sdkerr != nil {
		t.Errorf("Expect error but got nil")
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestDetachVolumeFailure(t *testing.T) {
	vngcloud := validSdkConfig()
	opt := computev2.NewDetachBlockVolumeRequest("ins-6f6b7238-1d57-4c4b-a683-225454a2e168", "this-is-fake-volume-id")
	sdkerr := vngcloud.Compute.DetachBlockVolume(context.Background(), opt)

	if sdkerr == nil {
		t.Fatalf("Expect error but got nil")
	}

	t.Log("Result: ", sdkerr)
	t.Log("PASS")
}

func TestAttachFloatingIpSuccess(t *testing.T) {
	// VOLUME vol-3aced398-5f8e-4040-84aa-7309a5c5b365 is IN-PROCESS"
	// volumeID="vol-3aced398-5f8e-4040-84aa-7309a5c5b365" nodeID="ins-869ad034-60c1-4f39-bb41-fcdf6b3d4bd4"
	vngcloud := validSdkConfig()
	serverID := "ins-1ac74cf8-df72-4ce2-926f-1c5f89ffda9f"
	netID := "net-in-53c08d94-9ab2-414a-8ee9-169d5b36d52c"
	opt := computev2.NewAttachFloatingIpRequest(serverID, netID)
	sdkerr := vngcloud.Compute.AttachFloatingIp(context.Background(), opt)

	if sdkerr != nil {
		t.Errorf("Expect nil but got %v", sdkerr)
	}

	t.Log("PASS")
}

func TestDetachFloatingIp(t *testing.T) {
	vngcloud := validSdkConfig()
	serverID := "ins-1ac74cf8-df72-4ce2-926f-1c5f89ffda9f"
	wanID := "wan-61dcdecc-85d2-4cea-892a-a4a11be52d02"
	netID := "net-in-53c08d95-9ab2-414a-8ee9-169d5b36d52c"
	opt := computev2.NewDetachFloatingIpRequest(serverID, wanID, netID)
	sdkerr := vngcloud.Compute.DetachFloatingIp(context.Background(), opt)

	if sdkerr != nil {
		t.Errorf("Expect nil but got %v", sdkerr)
	}

	t.Log("PASS")
}

func TestCreateDnsServer(t *testing.T) {
	vngcloud := validSdkConfigHanRegion()
	opt := computev2.NewCreateServerRequest(
		"test-server",
		"img-b5bf635e-0456-4765-b493-31d5fcfc05aa",
		"flav-8066e9ff-5d80-4e8f-aeae-9e8a934bfc44",
		"vtype-7a7a8610-34f5-11ee-be56-0242ac120002",
		30,
	)
	opt.Networks = []computev2.ServerNetworkInterface{
		{ProjectID: "pro-5ce9da27-8ac9-40db-8743-d80f6cbf1491", NetworkID: "net-6ad5cc2d-5dfe-4632-a578-6446e6503dd0", SubnetID: "sub-33ec4719-915f-4818-85b0-f17bdf7f899b", AttachFloating: true},
		{ProjectID: "pro-e5af9dda-cccb-4f49-bb15-de890cb015c7", NetworkID: "net-0dc4cf1e-d961-4483-b848-62ed86fa69f1", SubnetID: "sub-1a7e3339-5a73-4cd4-a998-77df31e39303", AttachFloating: false},
	}
	opt.NetworkID = opt.Networks[0].NetworkID
	opt.SubnetID = opt.Networks[0].SubnetID

	server, sdkerr := vngcloud.Compute.CreateServer(context.Background(), opt)

	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Log("Result: ", server)
	t.Log("PASS")
}

func TestCreateServerVks(t *testing.T) {
	vngcloud := validUserSdkConfig()

	opt := computev2.NewCreateServerRequest(
		"vsadad04f42",
		"img-e9e4240f-6534-47c3-b922-9489fdd30aa3",
		"flav-8066e9ff-5d80-4e8f-aeae-9e8a934bfc44",
		"vtype-7a7a8610-34f5-11ee-be56-0242ac120002",
		140)
	opt.AttachFloating = true
	opt.NetworkID = "net-7c072f8cdb"
	opt.SubnetID = "sub-07d3bf64684"
	opt.IsPoc = true
	opt.AutoRenew = false
	opt.Type = "VKS"
	opt.Product = "VKS"

	server, sdkerr := vngcloud.Compute.CreateServer(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Logf("Result: %v", server)
	t.Logf("PASS")
}

func TestListServerGroupPolicies(t *testing.T) {
	vngcloud := validAltUserSdkConfig()
	opt := computev2.NewListServerGroupPoliciesRequest()
	policies, sdkerr := vngcloud.Compute.ListServerGroupPolicies(context.Background(), opt)
	if sdkerr != nil {
		var sdkErr *sdkerror.SdkError
		if errors.As(sdkerr, &sdkErr) {
			t.Fatalf("Expect nil but got %v", sdkErr.ErrorCode())
		}
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Logf("Result: %v", policies.At(0))
}

func TestDeleteServerGroupByID(t *testing.T) {
	vngcloud := validAltUserSdkConfig()
	opt := computev2.NewDeleteServerGroupByIDRequest("server-group-ac0dc0ca-3ac3-4f52-a942-3269573ec1de")
	sdkerr := vngcloud.Compute.DeleteServerGroupByID(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Logf("PASS")
}

func TestListServerGroups(t *testing.T) {
	vngcloud := validAltUserSdkConfig()
	opt := computev2.NewListServerGroupsRequest(1, 10)
	groups, sdkerr := vngcloud.Compute.ListServerGroups(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Logf("Result: %v", groups)
}

func TestCreateServerGroup(t *testing.T) {
	vngcloud := validAltUserSdkConfig()
	opt := computev2.NewCreateServerGroupRequest(
		"test-server-group",
		"test server group description",
		"a2162216-cff2-11eb-b8bc-0242ac130003")
	groups, sdkerr := vngcloud.Compute.CreateServerGroup(context.Background(), opt)
	if sdkerr != nil {
		t.Fatalf("Expect nil but got %v", sdkerr)
	}

	t.Logf("Result: %v", groups)
}
