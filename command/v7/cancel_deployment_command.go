package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type CancelDeploymentCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	usage           interface{}    `usage:"CF_NAME cancel-deployment AGENT_NAME\n\nEXAMPLES:\n   dash cancel-deployment my-agent"`
	relatedCommands interface{}    `related_commands:"agent, push"`
}

func (cmd *CancelDeploymentCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor(
		"Canceling deployment for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.UserName}}...",
		map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
			"OrgName":   cmd.Config.TargetedOrganization().Name,
			"SpaceName": cmd.Config.TargetedSpace().Name,
			"UserName":  user.Name,
		},
	)

	application, warnings, err := cmd.Actor.GetApplicationByNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	deployment, warnings, err := cmd.Actor.GetLatestActiveDeploymentForApp(application.GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	warnings, err = cmd.Actor.CancelDeployment(deployment.GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayOK()
	cmd.UI.DisplayText("TIP: Run 'dash agent {{.AgentName}}' to view agent status.", map[string]interface{}{"AgentName": cmd.RequiredArgs.AgentName})
	return nil
}
