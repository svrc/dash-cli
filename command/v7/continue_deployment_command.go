package v7

import (
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/command/v7/shared"
)

type ContinueDeploymentCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	NoWait          bool           `long:"no-wait" description:"Exit when the first instance of the web process is healthy"`
	usage           interface{}    `usage:"CF_NAME continue-deployment AGENT_NAME [--no-wait]\n\nEXAMPLES:\n   dash continue-deployment my-agent"`
	relatedCommands interface{}    `related_commands:"agent, push"`
}

func (cmd *ContinueDeploymentCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor(
		"Continuing deployment for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.UserName}}...\n",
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

	warnings, err = cmd.Actor.ContinueDeployment(deployment.GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayText("Waiting for agent to deploy...\n")

	handleInstanceDetails := func(instanceDetails string) {
		cmd.UI.DisplayText(instanceDetails)
	}

	warnings, err = cmd.Actor.PollStartForDeployment(application, deployment.GUID, cmd.NoWait, handleInstanceDetails)
	cmd.UI.DisplayNewline()
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	summary, warnings, err := cmd.Actor.GetDetailedAppSummary(application.Name, application.SpaceGUID, false)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	appSummaryDisplayer := shared.NewAppSummaryDisplayer(cmd.UI)
	appSummaryDisplayer.AppDisplay(summary, false)

	cmd.UI.DisplayText("\nTIP: Run 'dash agent {{.AgentName}}' to view agent status.", map[string]interface{}{"AgentName": cmd.RequiredArgs.AgentName})
	return nil
}
