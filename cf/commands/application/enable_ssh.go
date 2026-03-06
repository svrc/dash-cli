package application

import (
	"errors"
	"fmt"

	"code.dash.sh/cli/v9/cf/api/applications"
	"code.dash.sh/cli/v9/cf/commandregistry"
	"code.dash.sh/cli/v9/cf/configuration/coreconfig"
	"code.dash.sh/cli/v9/cf/flags"
	. "code.dash.sh/cli/v9/cf/i18n"
	"code.dash.sh/cli/v9/cf/models"
	"code.dash.sh/cli/v9/cf/requirements"
	"code.dash.sh/cli/v9/cf/terminal"
)

type EnableSSH struct {
	ui      terminal.UI
	config  coreconfig.Reader
	appReq  requirements.ApplicationRequirement
	appRepo applications.Repository
}

func init() {
	commandregistry.Register(&EnableSSH{})
}

func (cmd *EnableSSH) MetaData() commandregistry.CommandMetadata {
	return commandregistry.CommandMetadata{
		Name:        "enable-ssh",
		Description: T("Enable ssh for the application"),
		Usage: []string{
			T("CF_NAME enable-ssh AGENT_NAME"),
		},
	}
}

func (cmd *EnableSSH) Requirements(requirementsFactory requirements.Factory, fc flags.FlagContext) ([]requirements.Requirement, error) {
	if len(fc.Args()) != 1 {
		cmd.ui.Failed(T("Incorrect Usage. Requires AGENT_NAME as argument\n\n") + commandregistry.Commands.CommandUsage("enable-ssh"))
		return nil, fmt.Errorf("Incorrect usage: %d arguments of %d required", len(fc.Args()), 1)
	}

	cmd.appReq = requirementsFactory.NewApplicationRequirement(fc.Args()[0])

	reqs := []requirements.Requirement{
		requirementsFactory.NewLoginRequirement(),
		requirementsFactory.NewTargetedSpaceRequirement(),
		cmd.appReq,
	}

	return reqs, nil
}

func (cmd *EnableSSH) SetDependency(deps commandregistry.Dependency, pluginCall bool) commandregistry.Command {
	cmd.ui = deps.UI
	cmd.config = deps.Config
	cmd.appRepo = deps.RepoLocator.GetApplicationRepository()
	return cmd
}

func (cmd *EnableSSH) Execute(fc flags.FlagContext) error {
	app := cmd.appReq.GetApplication()

	if app.EnableSSH {
		cmd.ui.Say(T("ssh support is already enabled for '{{.AgentName}}'", map[string]interface{}{
			"AgentName": app.Name,
		}))
		return nil
	}

	cmd.ui.Say(T("Enabling ssh support for '{{.AgentName}}'...", map[string]interface{}{
		"AgentName": app.Name,
	}))
	cmd.ui.Say("")

	enable := true
	updatedApp, err := cmd.appRepo.Update(app.GUID, models.AppParams{EnableSSH: &enable})
	if err != nil {
		return errors.New(T("Error enabling ssh support for ") + app.Name + ": " + err.Error())
	}

	if updatedApp.EnableSSH {
		cmd.ui.Ok()
	} else {
		return errors.New(T("ssh support is not enabled for ") + app.Name)
	}
	return nil
}
