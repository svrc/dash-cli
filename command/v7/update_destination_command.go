package v7

import (
	"errors"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/command/flag"
)

type UpdateLocalRouteDestinationCommand struct {
	BaseCommand

	RequiredArgs flag.AgentDomain `positional-args:"yes"`
	Hostname     string           `long:"hostname" short:"n" description:"Hostname for the HTTP local route (required for shared domains)"`
	AppProtocol  string           `long:"agent-protocol" description:"New Protocol for the local route destination (http1 or http2). Only applied to HTTP local routes"`
	Path         flag.V7RoutePath `long:"path" description:"Path for the HTTP route"`

	relatedCommands interface{} `related_commands:"local-routes, map-local-route, create-local-route, unmap-local-route"`
}

func (cmd UpdateLocalRouteDestinationCommand) Usage() string {
	return `
Edit an existing HTTP route:
   CF_NAME update-destination AGENT_NAME DOMAIN [--hostname HOSTNAME] [--agent-protocol PROTOCOL] [--path PATH]`
}

func (cmd UpdateLocalRouteDestinationCommand) Examples() string {
	return `
CF_NAME update-destination my-agent example.com --hostname myhost --agent-protocol http2                   # myhost.example.com
CF_NAME update destination my-agent example.com --hostname myhost --path foo --agent-protocol http2        # myhost.example.com/foo`
}

func (cmd UpdateLocalRouteDestinationCommand) Execute(args []string) error {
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
	route, warnings, err := cmd.Actor.GetLocalRouteByAttributes(domain, cmd.Hostname, path, 0)
	cmd.UI.DisplayWarnings(warnings)
	url := desiredURL(domain.Name, cmd.Hostname, path, 0)
	if err != nil {
		if _, ok := err.(actionerror.LocalRouteNotFoundError); ok {
			cmd.UI.DisplayText("Local route to be updated does not exist.")
			return err
		}
		return err
	}

	dest, err := cmd.Actor.GetLocalRouteDestinationByAppGUID(route, app.GUID)
	if err != nil {
		if _, ok := err.(actionerror.LocalRouteDestinationNotFoundError); !ok {
			cmd.UI.DisplayText("Local route's destination to be updated does not exist.")
			return err
		}
	}

	if cmd.AppProtocol == "" {
		cmd.AppProtocol = "http1"
	}

	if cmd.AppProtocol == "tcp" {
		return errors.New("Destination protocol must be 'http1' or 'http2'")
	}

	if dest.Protocol == cmd.AppProtocol {
		cmd.UI.DisplayText(" Agent '{{ .AgentName }}' is already using '{{ .AppProtocol }}'. Nothing has been updated", map[string]interface{}{
			"AgentName":   cmd.RequiredArgs.App,
			"AppProtocol": cmd.AppProtocol,
		})
		cmd.UI.DisplayOK()
		return nil
	}

	cmd.UI.DisplayTextWithFlavor("Updating destination protocol from {{.OldProtocol}} to {{.NewProtocol}} for local route {{.URL}} in org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...",
		map[string]interface{}{
			"OldProtocol": dest.Protocol,
			"NewProtocol": cmd.AppProtocol,
			"URL":         url,
			"User":        user.Name,
			"SpaceName":   cmd.Config.TargetedSpace().Name,
			"OrgName":     cmd.Config.TargetedOrganization().Name,
		})

	warnings, err = cmd.Actor.UpdateLocalRouteDestination(
		route.GUID,
		dest.GUID,
		cmd.AppProtocol,
	)

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}
	cmd.UI.DisplayOK()

	return nil
}
