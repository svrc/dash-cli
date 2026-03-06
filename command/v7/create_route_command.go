package v7

import (
	"fmt"

	"code.dash.sh/cli/v9/api/cloudcontroller/ccversion"
	"code.dash.sh/cli/v9/command"
	"code.dash.sh/cli/v9/resources"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/command/flag"
)

type CreateLocalRouteCommand struct {
	BaseCommand

	RequiredArgs    flag.Domain      `positional-args:"yes"`
	Hostname        string           `long:"hostname" short:"n" description:"Hostname for the HTTP local route (required for shared domains)"`
	Path            flag.V7RoutePath `long:"path" description:"Path for the HTTP local route"`
	Port            int              `long:"port" description:"Port for the TCP local route (default: random port)"`
	Options         []string         `long:"option" short:"o" description:"Set the value of a per-local-route option"`
	relatedCommands interface{}      `related_commands:"check-local-route, update-local-route, domains, map-local-route, local-routes, unmap-local-route"`
}

func (cmd CreateLocalRouteCommand) Usage() string {
	return `
Create an HTTP local route:
   CF_NAME create-local-route DOMAIN [--hostname HOSTNAME] [--path PATH] [--option OPTION=VALUE]
Create a TCP local route:
   CF_NAME create-local-route DOMAIN [--port PORT] [--option OPTION=VALUE]`
}

func (cmd CreateLocalRouteCommand) Examples() string {
	return `
CF_NAME create-local-route example.com                                                     # example.com
CF_NAME create-local-route example.com --hostname myapp                                    # myapp.example.com
CF_NAME create-local-route example.com --hostname myapp --path foo                         # myapp.example.com/foo
CF_NAME create-local-route example.com --port 5000                                         # example.com:5000
CF_NAME create-local-route example.com --hostname myapp -o loadbalancing=least-connection  # myapp.example.com with a per-local-route option
`
}

func (cmd CreateLocalRouteCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	domain := cmd.RequiredArgs.Domain
	hostname := cmd.Hostname
	pathName := cmd.Path.Path
	port := cmd.Port
	spaceName := cmd.Config.TargetedSpace().Name
	orgName := cmd.Config.TargetedOrganization().Name
	spaceGUID := cmd.Config.TargetedSpace().GUID
	url := desiredURL(domain, hostname, pathName, port)

	cmd.UI.DisplayTextWithFlavor("Creating local route {{.URL}} for org {{.Organization}} / space {{.Space}} as {{.User}}...",
		map[string]interface{}{
			"URL":          url,
			"User":         user.Name,
			"Space":        spaceName,
			"Organization": orgName,
		})

	var routeOptions map[string]*string
	if len(cmd.Options) > 0 && cmd.validateAPIVersionForPerRouteOptions() == nil {
		var wrongOptSpec *string
		routeOptions, wrongOptSpec = resources.CreateRouteOptions(cmd.Options)
		if wrongOptSpec != nil {
			return actionerror.LocalRouteOptionError{
				Name:       *wrongOptSpec,
				DomainName: domain,
				Path:       pathName,
				Host:       hostname,
			}
		}
	}
	route, warnings, err := cmd.Actor.CreateLocalRoute(spaceGUID, domain, hostname, pathName, port, routeOptions)

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		if _, ok := err.(actionerror.LocalRouteAlreadyExistsError); ok {
			cmd.UI.DisplayWarning(err.Error())
			cmd.UI.DisplayOK()
			return nil
		}
		return err
	}

	cmd.UI.DisplayText("Local route {{.URL}} has been created.",
		map[string]interface{}{
			"URL": route.URL,
		})

	cmd.UI.DisplayOK()
	return nil
}

func desiredURL(domain, hostname, path string, port int) string {
	url := ""

	if hostname != "" {
		url += hostname + "."
	}

	url += domain

	if path != "" {
		url += path
	}

	if port != 0 {
		url += fmt.Sprintf(":%d", port)
	}

	return url
}

func (cmd CreateLocalRouteCommand) validateAPIVersionForPerRouteOptions() error {
	err := command.MinimumCCAPIVersionCheck(cmd.Config.APIVersion(), ccversion.MinVersionPerRouteOpts)
	if err != nil {
		cmd.UI.DisplayWarning("Your CC API version ({{.APIVersion}}) does not support per-local-route options. Those will be ignored. Upgrade to a newer version of the API (minimum version {{.MinSupportedVersion}}).", map[string]interface{}{
			"APIVersion":          cmd.Config.APIVersion(),
			"MinSupportedVersion": ccversion.MinVersionPerRouteOpts,
		})
	}
	return err
}
