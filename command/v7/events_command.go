package v7

import (
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/util/ui"
)

type EventsCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	usage           interface{}    `usage:"CF_NAME events AGENT_NAME"`
	relatedCommands interface{}    `related_commands:"agent, logs, map-local-route, unmap-local-route"`
}

func (cmd EventsCommand) Execute(_ []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	appName := cmd.RequiredArgs.AgentName
	cmd.UI.DisplayTextWithFlavor("Getting events for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
		"AgentName": appName,
		"OrgName":   cmd.Config.TargetedOrganization().Name,
		"SpaceName": cmd.Config.TargetedSpace().Name,
		"Username":  user.Name,
	})

	events, warnings, err := cmd.Actor.GetRecentEventsByApplicationNameAndSpace(
		appName,
		cmd.Config.TargetedSpace().GUID,
	)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		cmd.UI.DisplayText("No events found.")
	}

	table := [][]string{
		{
			cmd.UI.TranslateText("time"),
			cmd.UI.TranslateText("event"),
			cmd.UI.TranslateText("actor"),
			cmd.UI.TranslateText("description"),
		},
	}

	for _, event := range events {
		table = append(table, []string{
			event.Time.Local().Format("2006-01-02T15:04:05.00-0700"),
			event.Type,
			event.ActorName,
			event.Description,
		})
	}

	cmd.UI.DisplayTableWithHeader("", table, ui.DefaultTableSpacePadding)

	return nil
}
