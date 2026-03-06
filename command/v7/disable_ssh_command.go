package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type DisableSSHCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	usage           interface{}    `usage:"CF_NAME disable-ssh AGENT_NAME"`
	relatedCommands interface{}    `related_commands:"disallow-space-ssh, space-ssh-allowed, ssh, ssh-enabled"`
}

func (cmd *DisableSSHCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor("Disabling ssh support for agent {{.AgentName}} as {{.CurrentUserName}}...", map[string]interface{}{
		"AgentName":       cmd.RequiredArgs.AgentName,
		"CurrentUserName": user.Name,
	})

	app, getAppWarnings, err := cmd.Actor.GetApplicationByNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	if err != nil {
		return err
	}
	cmd.UI.DisplayWarnings(getAppWarnings)

	appFeature, getAppFeatureWarnings, err := cmd.Actor.GetAppFeature(app.GUID, "ssh")
	if err != nil {
		return err
	}

	cmd.UI.DisplayWarnings(getAppFeatureWarnings)

	if !appFeature.Enabled {
		cmd.UI.DisplayTextWithFlavor("ssh support for agent '{{.AgentName}}' is already disabled.", map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
		})
	}

	updateSSHWarnings, err := cmd.Actor.UpdateAppFeature(app, false, "ssh")
	if err != nil {
		return err
	}

	cmd.UI.DisplayWarnings(updateSSHWarnings)
	cmd.UI.DisplayOK()
	return nil
}
