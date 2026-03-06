package v7

import (
	"strconv"
	"strings"

	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/resources"
	"code.dash.sh/cli/v9/util/ui"
)

type LocalRoutesCommand struct {
	BaseCommand

	usage           interface{} `usage:"CF_NAME local-routes [--org-level]"`
	relatedCommands interface{} `related_commands:"check-local-route, create-local-route, domains, map-local-route, unmap-local-route"`
	Orglevel        bool        `long:"org-level" description:"List all the local routes for all spaces of current organization"`
	Labels          string      `long:"labels" description:"Selector to filter local routes by labels"`
}

func (cmd LocalRoutesCommand) Execute(args []string) error {
	var (
		routes   []resources.LocalRoute
		warnings v7action.Warnings
		err      error
	)

	err = cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	currentUser, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	targetedOrg := cmd.Config.TargetedOrganization()
	targetedSpace := cmd.Config.TargetedSpace()

	if cmd.Orglevel {
		cmd.UI.DisplayTextWithFlavor("Getting local routes for org {{.CurrentOrg}} as {{.CurrentUser}}...\n", map[string]interface{}{
			"CurrentOrg":  targetedOrg.Name,
			"CurrentUser": currentUser.Name,
		})
		routes, warnings, err = cmd.Actor.GetLocalRoutesByOrg(targetedOrg.GUID, cmd.Labels)
	} else {
		cmd.UI.DisplayTextWithFlavor("Getting local routes for org {{.CurrentOrg}} / space {{.CurrentSpace}} as {{.CurrentUser}}...\n", map[string]interface{}{
			"CurrentOrg":   targetedOrg.Name,
			"CurrentSpace": targetedSpace.Name,
			"CurrentUser":  currentUser.Name,
		})
		routes, warnings, err = cmd.Actor.GetLocalRoutesBySpace(targetedSpace.GUID, cmd.Labels)
	}

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	routeSummaries, warnings, err := cmd.Actor.GetLocalRouteSummaries(routes)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	if len(routes) > 0 {
		cmd.displayRoutesTable(routeSummaries)
	} else {
		cmd.UI.DisplayText("No local routes found.")
	}

	return nil
}

func (cmd LocalRoutesCommand) displayRoutesTable(routeSummaries []v7action.LocalRouteSummary) {
	var routesTable = [][]string{
		{
			cmd.UI.TranslateText("space"),
			cmd.UI.TranslateText("host"),
			cmd.UI.TranslateText("domain"),
			cmd.UI.TranslateText("port"),
			cmd.UI.TranslateText("path"),
			cmd.UI.TranslateText("protocol"),
			cmd.UI.TranslateText("agent-protocol"),
			cmd.UI.TranslateText("agent-port"),
			cmd.UI.TranslateText("agents"),
			cmd.UI.TranslateText("service instance"),
			cmd.UI.TranslateText("options"),
		},
	}

	for _, routeSummary := range routeSummaries {
		port := ""
		if routeSummary.Port != 0 {
			port = strconv.Itoa(routeSummary.Port)
		}
		routesTable = append(routesTable, []string{
			routeSummary.SpaceName,
			routeSummary.Host,
			routeSummary.DomainName,
			port,
			routeSummary.Path,
			routeSummary.Protocol,
			strings.Join(routeSummary.AppProtocols, ", "),
			strings.Join(routeSummary.AppPorts, ", "),
			strings.Join(routeSummary.AppNames, ", "),
			routeSummary.ServiceInstanceName,
			routeSummary.LocalRoute.FormattedOptions(),
		})
	}

	cmd.UI.DisplayTableWithHeader("", routesTable, ui.DefaultTableSpacePadding)
}
