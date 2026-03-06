package v7

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccversion"
	"code.dash.sh/cli/v9/command"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/resources"
)

type MapLocalRouteCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentDomain `positional-args:"yes"`
	Hostname        string           `long:"hostname" short:"n" description:"Hostname for the HTTP local route (required for shared domains)"`
	Path            flag.V7RoutePath `long:"path" description:"Path for the HTTP local route"`
	Port            int              `long:"port" description:"Port for the TCP local route (default: random port)"`
	AppProtocol     string           `long:"agent-protocol" description:"[Beta flag, subject to change] Protocol for the local route destination (default: http1). Only applied to HTTP local routes"`
	AppPort         int              `long:"agent-port" description:"[Beta flag, subject to change] Agent port for the local route destination (default: 8080). Only applied to HTTP local routes"`
	Options         []string         `long:"option" short:"o" description:"Set the value of a per-local-route option"`
	relatedCommands interface{}      `related_commands:"create-local-route, update-local-route, local-routes, unmap-local-route"`
}

func (cmd MapLocalRouteCommand) Usage() string {
	return `
Map an HTTP local route:
   CF_NAME map-local-route AGENT_NAME DOMAIN [--hostname HOSTNAME] [--path PATH] [--agent-protocol PROTOCOL] [--agent-port PORT] [--option OPTION=VALUE]

Map a TCP local route:
   CF_NAME map-local-route AGENT_NAME DOMAIN [--port PORT] [--option OPTION=VALUE]`
}

func (cmd MapLocalRouteCommand) Examples() string {
	return `
CF_NAME map-local-route my-agent example.com                                                      # example.com
CF_NAME map-local-route my-agent example.com --hostname myhost                                    # myhost.example.com
CF_NAME map-local-route my-agent example.com --hostname myhost -o loadbalancing=least-connection  # myhost.example.com with a per-local-route option
CF_NAME map-local-route my-agent example.com --hostname myhost --path foo                         # myhost.example.com/foo
CF_NAME map-local-route my-agent example.com --hostname myhost --agent-protocol http2               # myhost.example.com
CF_NAME map-local-route my-agent example.com --hostname myhost --agent-port 8090                    # myhost.example.com
CF_NAME map-local-route my-agent example.com --port 5000                                          # example.com:5000`
}

func (cmd MapLocalRouteCommand) Execute(args []string) error {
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
		if _, ok := err.(actionerror.LocalRouteNotFoundError); !ok {
			return err
		}

		var routeOptions map[string]*string
		if len(cmd.Options) > 0 && cmd.validateAPIVersionForPerRouteOptions() == nil {
			var wrongOptSpec *string
			routeOptions, wrongOptSpec = resources.CreateRouteOptions(cmd.Options)
			if wrongOptSpec != nil {
				return actionerror.LocalRouteOptionError{
					Name:       *wrongOptSpec,
					DomainName: domain.Name,
					Path:       path,
					Host:       cmd.Hostname,
				}
			}
		}

		cmd.UI.DisplayTextWithFlavor("Creating local route {{.URL}} for org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...",
			map[string]interface{}{
				"URL":       url,
				"User":      user.Name,
				"SpaceName": cmd.Config.TargetedSpace().Name,
				"OrgName":   cmd.Config.TargetedOrganization().Name,
			})

		route, warnings, err = cmd.Actor.CreateLocalRoute(
			cmd.Config.TargetedSpace().GUID,
			domain.Name,
			cmd.Hostname,
			path,
			cmd.Port,
			routeOptions,
		)
		cmd.UI.DisplayWarnings(warnings)
		if err != nil {
			return err
		}
		cmd.UI.DisplayOK()
	} else {
		if len(cmd.Options) > 0 {
			return actionerror.LocalRouteOptionSupportError{ErrorText: "Local route specific options can only be specified for nonexistent local routes."}
		}
	}

	if cmd.AppProtocol != "" {
		cmd.UI.DisplayTextWithFlavor("Mapping local route {{.URL}} to agent {{.AgentName}} with protocol {{.Protocol}} in org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...", map[string]interface{}{
			"URL":       route.URL,
			"AgentName": cmd.RequiredArgs.App,
			"User":      user.Name,
			"SpaceName": cmd.Config.TargetedSpace().Name,
			"OrgName":   cmd.Config.TargetedOrganization().Name,
			"Protocol":  cmd.AppProtocol,
		})

	} else {
		cmd.UI.DisplayTextWithFlavor("Mapping local route {{.URL}} to agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...", map[string]interface{}{
			"URL":       route.URL,
			"AgentName": cmd.RequiredArgs.App,
			"User":      user.Name,
			"SpaceName": cmd.Config.TargetedSpace().Name,
			"OrgName":   cmd.Config.TargetedOrganization().Name,
		})
	}
	dest, err := cmd.Actor.GetLocalRouteDestinationByAppGUID(route, app.GUID)
	if err != nil {
		if _, ok := err.(actionerror.LocalRouteDestinationNotFoundError); !ok {
			return err
		}
	}
	if dest.GUID != "" {
		cmd.UI.DisplayText("Agent '{{ .AgentName }}' is already mapped to local route '{{ .URL}}'. Nothing has been updated.", map[string]interface{}{
			"AgentName": cmd.RequiredArgs.App,
			"URL":       route.URL,
		})
		cmd.UI.DisplayOK()
		return nil
	}

	warnings, err = cmd.Actor.MapLocalRoute(route.GUID, app.GUID, cmd.AppProtocol, cmd.AppPort)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}
	cmd.UI.DisplayOK()

	return nil
}

func (cmd MapLocalRouteCommand) validateAPIVersionForPerRouteOptions() error {
	err := command.MinimumCCAPIVersionCheck(cmd.Config.APIVersion(), ccversion.MinVersionPerRouteOpts)
	if err != nil {
		cmd.UI.DisplayWarning("Your CC API version ({{.APIVersion}}) does not support per-local-route options."+
			"Upgrade to a newer version of the API (minimum version {{.MinSupportedVersion}}). ", map[string]interface{}{
			"APIVersion":          cmd.Config.APIVersion(),
			"MinSupportedVersion": ccversion.MinVersionPerRouteOpts,
		})
	}
	return err
}
