package v7

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/command/flag"
)

type UnmapLocalRouteCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentDomain `positional-args:"yes"`
	Hostname        string           `long:"hostname" short:"n" description:"Hostname used to identify the HTTP local route"`
	Path            flag.V7RoutePath `long:"path" description:"Path used to identify the HTTP local route"`
	Port            int              `long:"port" description:"Port used to identify the TCP local route"`
	relatedCommands interface{}      `related_commands:"delete-local-route, map-local-route, local-routes"`
}

func (cmd UnmapLocalRouteCommand) Usage() string {
	return `
Unmap an HTTP local route:
   CF_NAME unmap-local-route AGENT_NAME DOMAIN [--hostname HOSTNAME] [--path PATH]

Unmap a TCP local route:
   CF_NAME unmap-local-route AGENT_NAME DOMAIN --port PORT`
}

func (cmd UnmapLocalRouteCommand) Examples() string {
	return `
CF_NAME unmap-local-route my-agent example.com                              # example.com
CF_NAME unmap-local-route my-agent example.com --hostname myhost            # myhost.example.com
CF_NAME unmap-local-route my-agent example.com --hostname myhost --path foo # myhost.example.com/foo
CF_NAME unmap-local-route my-agent example.com --port 5000                  # example.com:5000`
}

func (cmd UnmapLocalRouteCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	domain, warnings, err := cmd.Actor.GetDomainByName(cmd.RequiredArgs.Domain)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	spaceGUID := cmd.Config.TargetedSpace().GUID
	app, warnings, err := cmd.Actor.GetApplicationByNameAndSpace(cmd.RequiredArgs.App, spaceGUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	path := cmd.Path.Path
	route, warnings, err := cmd.Actor.GetLocalRouteByAttributes(domain, cmd.Hostname, path, cmd.Port)
	url := desiredURL(domain.Name, cmd.Hostname, path, cmd.Port)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor("Removing local route {{.URL}} from agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...", map[string]interface{}{
		"URL":       url,
		"AgentName": cmd.RequiredArgs.App,
		"User":      user.Name,
		"SpaceName": cmd.Config.TargetedSpace().Name,
		"OrgName":   cmd.Config.TargetedOrganization().Name,
	})

	destination, err := cmd.Actor.GetLocalRouteDestinationByAppGUID(route, app.GUID)
	if err != nil {
		if _, ok := err.(actionerror.LocalRouteDestinationNotFoundError); ok {
			cmd.UI.DisplayText("Local route to be unmapped is not currently mapped to the agent.")
			cmd.UI.DisplayOK()
			return nil
		}

		return err
	}

	warnings, err = cmd.Actor.UnmapLocalRoute(route.GUID, destination.GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayOK()

	return nil
}
