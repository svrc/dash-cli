package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type SetDropletCommand struct {
	BaseCommand
	RequiredArgs    flag.AgentDroplet `positional-args:"yes"`
	usage           interface{}       `usage:"CF_NAME set-droplet AGENT_NAME DROPLET_GUID"`
	relatedCommands interface{}       `related_commands:"agent, droplets, stage, push, packages, create-package"`
}

func (cmd SetDropletCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	appName := cmd.RequiredArgs.AgentName
	dropletGUID := cmd.RequiredArgs.DropletGUID
	org := cmd.Config.TargetedOrganization()
	space := cmd.Config.TargetedSpace()

	cmd.UI.DisplayTextWithFlavor("Setting agent {{.AgentName}} to droplet {{.DropletGUID}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
		"AgentName":   appName,
		"DropletGUID": dropletGUID,
		"OrgName":     org.Name,
		"SpaceName":   space.Name,
		"Username":    user.Name,
	})

	warnings, err := cmd.Actor.SetApplicationDropletByApplicationNameAndSpace(appName, space.GUID, dropletGUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayOK()

	return nil
}
