package resources

import (
	"code.cloudfoundry.org/jsonry"
	"code.dash.sh/cli/v9/types"
)

type LocalRouteBinding struct {
	GUID                string               `jsonry:"guid,omitempty"`
	RouteServiceURL     string               `jsonry:"route_service_url,omitempty"`
	ServiceInstanceGUID string               `jsonry:"relationships.service_instance.data.guid,omitempty"`
	RouteGUID           string               `jsonry:"relationships.route.data.guid,omitempty"`
	LastOperation       LastOperation        `jsonry:"last_operation"`
	Parameters          types.OptionalObject `jsonry:"parameters"`
}

func (s LocalRouteBinding) MarshalJSON() ([]byte, error) {
	return jsonry.Marshal(s)
}

func (s *LocalRouteBinding) UnmarshalJSON(data []byte) error {
	return jsonry.Unmarshal(data, s)
}
