package v7

import (
	"fmt"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccversion"
	"code.dash.sh/cli/v9/command"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/resources"
)

type UpdateLocalRouteCommand struct {
	BaseCommand

	RequiredArgs    flag.Domain      `positional-args:"yes"`
	Hostname        string           `long:"hostname" short:"n" description:"Hostname for the HTTP local route (required for shared domains)"`
	Path            flag.V7RoutePath `long:"path" description:"Path for the HTTP local route"`
	Options         []string         `long:"option" short:"o" description:"Set the value of a per-local-route option"`
	RemoveOptions   []string         `long:"remove-option" short:"r" description:"Remove an option with the given name"`
	relatedCommands interface{}      `related_commands:"check-local-route, domains, map-local-route, local-routes, unmap-local-route"`
}

func (cmd UpdateLocalRouteCommand) Usage() string {
	return `
Update an existing HTTP local route:
   CF_NAME update-local-route DOMAIN [--hostname HOSTNAME] [--path PATH] [--option OPTION=VALUE] [--remove-option OPTION]`
}

func (cmd UpdateLocalRouteCommand) Examples() string {
	return `
CF_NAME update-local-route example.com -o loadbalancing=round-robin,
CF_NAME update-local-route example.com -o loadbalancing=least-connection,
CF_NAME update-local-route example.com -r loadbalancing,
CF_NAME update-local-route example.com --hostname myhost --path foo -o loadbalancing=round-robin`
}
func (cmd UpdateLocalRouteCommand) Execute(args []string) error {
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

	path := cmd.Path.Path

	route, warnings, err := cmd.Actor.GetLocalRouteByAttributes(domain, cmd.Hostname, path, 0)
	url := desiredURL(domain.Name, cmd.Hostname, path, 0)
	cmd.UI.DisplayWarnings(warnings)

	if err != nil {
		if _, ok := err.(actionerror.LocalRouteNotFoundError); !ok {
			return err
		}
	}

	// Update local route only works for per local route options. The command will fail instead instead of just
	// ignoring the per-local-route options like it is the case for create-local-route and map-local-route.
	err = cmd.validateAPIVersionForPerRouteOptions()
	if err != nil {
		return err
	}

	if cmd.Options == nil && cmd.RemoveOptions == nil {
		return actionerror.LocalRouteOptionSupportError{
			ErrorText: fmt.Sprintf("No options were specified for the update of the local route %s", route.URL)}
	}

	if len(cmd.Options) > 0 {
		routeOpts, wrongOptSpec := resources.CreateRouteOptions(cmd.Options)
		if wrongOptSpec != nil {
			return actionerror.LocalRouteOptionError{
				Name:       *wrongOptSpec,
				DomainName: domain.Name,
				Path:       path,
				Host:       cmd.Hostname,
			}
		}

		cmd.UI.DisplayTextWithFlavor("Updating local route {{.URL}} for org {{.OrgName}} / space {{.SpaceName}} as {{.User}}...",
			map[string]interface{}{
				"URL":       url,
				"User":      user.Name,
				"SpaceName": cmd.Config.TargetedSpace().Name,
				"OrgName":   cmd.Config.TargetedOrganization().Name,
			})
		route, warnings, err = cmd.Actor.UpdateLocalRoute(
			route.GUID,
			routeOpts,
		)
		cmd.UI.DisplayWarnings(warnings)
		if err != nil {
			return err
		}
	}

	if cmd.RemoveOptions != nil {
		inputRouteOptions := resources.RemoveRouteOptions(cmd.RemoveOptions)
		route, warnings, err = cmd.Actor.UpdateLocalRoute(
			route.GUID,
			inputRouteOptions,
		)
		cmd.UI.DisplayWarnings(warnings)
		if err != nil {
			return err
		}
	}

	cmd.UI.DisplayText("Local route {{.URL}} has been updated",
		map[string]interface{}{
			"URL": route.URL,
		})
	cmd.UI.DisplayOK()

	return nil
}

func (cmd UpdateLocalRouteCommand) validateAPIVersionForPerRouteOptions() error {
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
