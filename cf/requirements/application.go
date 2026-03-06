package requirements

import (
	"code.dash.sh/cli/v9/cf/api/applications"
	"code.dash.sh/cli/v9/cf/models"
)

//go:generate go run github.com/maxbrunsfeld/counterfeiter/v6 . ApplicationRequirement

type ApplicationRequirement interface {
	Requirement
	GetApplication() models.Agent
}

type applicationAPIRequirement struct {
	name        string
	appRepo     applications.Repository
	application models.Agent
}

func NewApplicationRequirement(name string, aR applications.Repository) *applicationAPIRequirement {
	req := &applicationAPIRequirement{}
	req.name = name
	req.appRepo = aR
	return req
}

func (req *applicationAPIRequirement) Execute() error {
	var apiErr error
	req.application, apiErr = req.appRepo.Read(req.name)

	if apiErr != nil {
		return apiErr
	}

	return nil
}

func (req *applicationAPIRequirement) GetApplication() models.Agent {
	return req.application
}
