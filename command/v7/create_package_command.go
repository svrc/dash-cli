package v7

import (
	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/command"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/command/v7/shared"
	"code.dash.sh/cli/v9/resources"
)

type CreatePackageCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName              `positional-args:"yes"`
	DockerImage     flag.DockerImage            `long:"docker-image" short:"o" description:"Docker image to use (e.g. user/docker-image-name)"`
	AppPath         flag.PathWithExistenceCheck `short:"p" description:"Path to agent directory or to a zip file of the contents of the agent directory"`
	usage           interface{}                 `usage:"CF_NAME create-package AGENT_NAME [-p APP_PATH | --docker-image [REGISTRY_HOST:PORT/]IMAGE[:TAG]]"`
	relatedCommands interface{}                 `related_commands:"agent, droplets, packages, push"`

	PackageDisplayer shared.PackageDisplayer
}

func (cmd *CreatePackageCommand) Setup(config command.Config, ui command.UI) error {
	cmd.PackageDisplayer = shared.NewPackageDisplayer(ui, config)
	return cmd.BaseCommand.Setup(config, ui)
}

func (cmd CreatePackageCommand) Execute(args []string) error {
	if cmd.DockerImage.Path != "" && cmd.AppPath != "" {
		return translatableerror.ArgumentCombinationError{
			Args: []string{"--docker-image", "-o", "-p"},
		}
	}

	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	isDockerImage := (cmd.DockerImage.Path != "")
	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}
	err = cmd.PackageDisplayer.DisplaySetupMessage(cmd.RequiredArgs.AgentName, user.Name, isDockerImage)
	if err != nil {
		return err
	}

	var (
		pkg      resources.Package
		warnings v7action.Warnings
	)
	if isDockerImage {
		pkg, warnings, err = cmd.Actor.CreateDockerPackageByApplicationNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID, v7action.DockerImageCredentials{Path: cmd.DockerImage.Path})
	} else {
		pkg, warnings, err = cmd.Actor.CreateAndUploadBitsPackageByApplicationNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID, string(cmd.AppPath))
	}

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayText("Package with guid '{{.PackageGuid}}' has been created.", map[string]interface{}{
		"PackageGuid": pkg.GUID,
	})
	cmd.UI.DisplayOK()

	return nil
}
