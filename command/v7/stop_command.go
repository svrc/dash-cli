package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type StopCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	usage           interface{}    `usage:"CF_NAME stop AGENT_NAME"`
	relatedCommands interface{}    `related_commands:"restart, scale, start"`
}

func (cmd StopCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	app, warnings, err := cmd.Actor.GetApplicationByNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	if !app.Started() {
		cmd.UI.DisplayTextWithFlavor("Agent {{.AgentName}} is already stopped.",
			map[string]interface{}{
				"AgentName": cmd.RequiredArgs.AgentName,
			})
		cmd.UI.DisplayOK()
		return nil
	}

	cmd.UI.DisplayTextWithFlavor("Stopping agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
		"AgentName": cmd.RequiredArgs.AgentName,
		"OrgName":   cmd.Config.TargetedOrganization().Name,
		"SpaceName": cmd.Config.TargetedSpace().Name,
		"Username":  user.Name,
	})
	warnings, err = cmd.Actor.StopApplication(app.GUID)

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayOK()

	return nil
}
