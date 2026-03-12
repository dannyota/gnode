package v1

import "danny.vn/gnode/client"

func getVolumeTypeByIDURL(sc *client.ServiceClient, opts *GetVolumeTypeByIDRequest) string {
	return sc.ServiceURL(
		sc.ProjectID,
		"volume_types",
		opts.VolumeTypeID)
}

func getDefaultVolumeTypeURL(sc *client.ServiceClient) string {
	return sc.ServiceURL(
		sc.ProjectID,
		"volume_default_id")
}

func getVolumeTypeZonesURL(sc *client.ServiceClient, opts *GetVolumeTypeZonesRequest) string {
	query, err := opts.ToQuery()
	if err != nil {
		query = opts.getDefaultQuery()
	}
	return sc.ServiceURL(
		sc.ProjectID,
		"volume_type_zones",
	) + "?" + query
}

func getVolumeTypesURL(sc *client.ServiceClient, opts *GetListVolumeTypeRequest) string {
	return sc.ServiceURL(
		sc.ProjectID,
		opts.VolumeTypeZoneID,
		"volume_types",
	)
}
