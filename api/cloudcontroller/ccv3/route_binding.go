package ccv3

import (
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3/internal"
	"code.dash.sh/cli/v9/resources"
)

func (client *Client) CreateRouteBinding(binding resources.LocalRouteBinding) (JobURL, Warnings, error) {
	return client.MakeRequest(RequestParams{
		RequestName: internal.PostRouteBindingRequest,
		RequestBody: binding,
	})
}

func (client *Client) GetRouteBindings(query ...Query) ([]resources.LocalRouteBinding, IncludedResources, Warnings, error) {
	var result []resources.LocalRouteBinding

	included, warnings, err := client.MakeListRequest(RequestParams{
		RequestName:  internal.GetRouteBindingsRequest,
		Query:        query,
		ResponseBody: resources.LocalRouteBinding{},
		AppendToList: func(item interface{}) error {
			result = append(result, item.(resources.LocalRouteBinding))
			return nil
		},
	})

	return result, included, warnings, err
}

func (client *Client) DeleteRouteBinding(guid string) (JobURL, Warnings, error) {
	return client.MakeRequest(RequestParams{
		RequestName: internal.DeleteRouteBindingRequest,
		URIParams:   internal.Params{"route_binding_guid": guid},
	})
}
