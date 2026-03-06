package ccv3

import (
	"code.dash.sh/cli/v9/api/cloudcontroller/ccerror"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3/internal"
	"code.dash.sh/cli/v9/resources"
)

// CreateApplication creates an application with the given settings.
func (client *Client) CreateApplication(app resources.Agent) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent

	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PostApplicationRequest,
		RequestBody:  app,
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}

func (client *Client) GetApplicationByNameAndSpace(appName string, spaceGUID string) (resources.Agent, Warnings, error) {
	apps, warnings, err := client.GetApplications(
		Query{Key: NameFilter, Values: []string{appName}},
		Query{Key: SpaceGUIDFilter, Values: []string{spaceGUID}},
		Query{Key: PerPage, Values: []string{"1"}},
		Query{Key: Page, Values: []string{"1"}},
	)
	if err != nil {
		return resources.Agent{}, warnings, err
	}

	if len(apps) == 0 {
		return resources.Agent{}, warnings, ccerror.AgentNotFoundError{Name: appName}
	}

	return apps[0], warnings, nil
}

// GetApplications lists applications with optional queries.
func (client *Client) GetApplications(query ...Query) ([]resources.Agent, Warnings, error) {
	var apps []resources.Agent

	_, warnings, err := client.MakeListRequest(RequestParams{
		RequestName:  internal.GetApplicationsRequest,
		Query:        query,
		ResponseBody: resources.Agent{},
		AppendToList: func(item interface{}) error {
			apps = append(apps, item.(resources.Agent))
			return nil
		},
	})

	return apps, warnings, err
}

// UpdateApplication updates an application with the given settings.
func (client *Client) UpdateApplication(app resources.Agent) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent

	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PatchApplicationRequest,
		URIParams:    internal.Params{"app_guid": app.GUID},
		RequestBody:  app,
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}

// UpdateApplicationName updates an application with the new name given
func (client *Client) UpdateApplicationName(newAppName string, appGUID string) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent
	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PatchApplicationRequest,
		URIParams:    internal.Params{"app_guid": appGUID},
		RequestBody:  resources.AgentNameOnly{Name: newAppName},
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}

// UpdateApplicationRestart restarts the given application.
func (client *Client) UpdateApplicationRestart(appGUID string) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent

	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PostApplicationActionRestartRequest,
		URIParams:    internal.Params{"app_guid": appGUID},
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}

// UpdateApplicationStart starts the given application.
func (client *Client) UpdateApplicationStart(appGUID string) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent

	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PostApplicationActionStartRequest,
		URIParams:    internal.Params{"app_guid": appGUID},
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}

// UpdateApplicationStop stops the given application.
func (client *Client) UpdateApplicationStop(appGUID string) (resources.Agent, Warnings, error) {
	var responseBody resources.Agent

	_, warnings, err := client.MakeRequest(RequestParams{
		RequestName:  internal.PostApplicationActionStopRequest,
		URIParams:    internal.Params{"app_guid": appGUID},
		ResponseBody: &responseBody,
	})

	return responseBody, warnings, err
}
