package v7

import (
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/command/v7/shared"
)

type AgentCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	GUID            bool           `long:"guid" description:"Retrieve and display the given agent's guid.  All other health and status output for the agent is suppressed."`
	usage           interface{}    `usage:"CF_NAME agent AGENT_NAME [--guid]"`
	relatedCommands interface{}    `related_commands:"agents, events, logs, map-local-route, unmap-local-route, push"`
}

func (cmd AgentCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	if cmd.GUID {
		return cmd.displayAppGUID()
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor("Showing health and status for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
		"AgentName": cmd.RequiredArgs.AgentName,
		"OrgName":   cmd.Config.TargetedOrganization().Name,
		"SpaceName": cmd.Config.TargetedSpace().Name,
		"Username":  user.Name,
	})
	cmd.UI.DisplayNewline()

	appSummaryDisplayer := shared.NewAppSummaryDisplayer(cmd.UI)
	summary, warnings, err := cmd.Actor.GetDetailedAppSummary(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID, false)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	appSummaryDisplayer.AppDisplay(summary, false)
	return nil
}

func (cmd AgentCommand) displayAppGUID() error {
	app, warnings, err := cmd.Actor.GetApplicationByNameAndSpace(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayText(app.GUID)
	return nil
}
