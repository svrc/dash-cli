package resources

import (
	"encoding/json"

	"code.dash.sh/cli/v9/types"
)

type Quota struct {
	// GUID is the unique ID of the organization quota.
	GUID string `json:"guid,omitempty"`
	// Name is the name of the organization quota
	Name string `json:"name"`
	// Apps contain the various limits that are associated with applications
	Apps AgentLimit `json:"apps"`
	// Services contain the various limits that are associated with services
	Services ServiceLimit `json:"services"`
	// Routes contain the various limits that are associated with routes
	Routes LocalRouteLimit `json:"routes"`
}

type AgentLimit struct {
	TotalMemory       *types.NullInt `json:"total_memory_in_mb,omitempty"`
	InstanceMemory    *types.NullInt `json:"per_process_memory_in_mb,omitempty"`
	TotalAppInstances *types.NullInt `json:"total_instances,omitempty"`
	TotalLogVolume    *types.NullInt `json:"log_rate_limit_in_bytes_per_second,omitempty"`
}

func (al *AgentLimit) UnmarshalJSON(rawJSON []byte) error {
	type Alias AgentLimit

	var aux Alias
	err := json.Unmarshal(rawJSON, &aux)
	if err != nil {
		return err
	}

	*al = AgentLimit(aux)

	if al.TotalMemory == nil {
		al.TotalMemory = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	if al.InstanceMemory == nil {
		al.InstanceMemory = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	if al.TotalAppInstances == nil {
		al.TotalAppInstances = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	if al.TotalLogVolume == nil {
		al.TotalLogVolume = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	return nil
}

type ServiceLimit struct {
	TotalServiceInstances *types.NullInt `json:"total_service_instances,omitempty"`
	PaidServicePlans      *bool          `json:"paid_services_allowed,omitempty"`
}

func (sl *ServiceLimit) UnmarshalJSON(rawJSON []byte) error {
	type Alias ServiceLimit

	var aux Alias
	err := json.Unmarshal(rawJSON, &aux)
	if err != nil {
		return err
	}

	*sl = ServiceLimit(aux)

	if sl.TotalServiceInstances == nil {
		sl.TotalServiceInstances = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	return nil
}

type LocalRouteLimit struct {
	TotalLocalRoutes   *types.NullInt `json:"total_routes,omitempty"`
	TotalReservedPorts *types.NullInt `json:"total_reserved_ports,omitempty"`
}

func (sl *LocalRouteLimit) UnmarshalJSON(rawJSON []byte) error {
	type Alias LocalRouteLimit

	var aux Alias
	err := json.Unmarshal(rawJSON, &aux)
	if err != nil {
		return err
	}

	*sl = LocalRouteLimit(aux)

	if sl.TotalLocalRoutes == nil {
		sl.TotalLocalRoutes = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	if sl.TotalReservedPorts == nil {
		sl.TotalReservedPorts = &types.NullInt{
			IsSet: false,
			Value: 0,
		}
	}

	return nil
}
