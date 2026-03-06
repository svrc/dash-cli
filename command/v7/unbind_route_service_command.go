package v7

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/command/v7/shared"
)

type UnbindLocalRouteServiceCommand struct {
	BaseCommand

	RequiredArgs    flag.LocalRouteServiceArgs `positional-args:"yes"`
	Force           bool                       `short:"f" description:"Force unbinding without confirmation"`
	Hostname        string                     `long:"hostname" short:"n" description:"Hostname used in combination with DOMAIN to specify the local route to unbind"`
	Path            flag.V7RoutePath           `long:"path" description:"Path used in combination with HOSTNAME and DOMAIN to specify the local route to unbind"`
	Wait            bool                       `short:"w" long:"wait" description:"Wait for the operation to complete"`
	relatedCommands interface{}                `related_commands:"delete-service, local-routes, services"`
}

func (cmd UnbindLocalRouteServiceCommand) Execute(args []string) error {
	if err := cmd.SharedActor.CheckTarget(true, true); err != nil {
		return err
	}

	if !cmd.Force {
		delete, err := cmd.displayPrompt()
		if err != nil {
			return err
		}

		if !delete {
			cmd.UI.DisplayText("Unbind cancelled")
			return nil
		}
	}

	if err := cmd.displayIntro(); err != nil {
		return err
	}

	stream, warnings, err := cmd.Actor.DeleteLocalRouteBinding(v7action.DeleteLocalRouteBindingParams{
		SpaceGUID:           cmd.Config.TargetedSpace().GUID,
		ServiceInstanceName: cmd.RequiredArgs.ServiceInstance,
		DomainName:          cmd.RequiredArgs.Domain,
		Hostname:            cmd.Hostname,
		Path:                cmd.Path.Path,
	})
	cmd.UI.DisplayWarnings(warnings)
	switch err.(type) {
	case nil:
	case actionerror.LocalRouteBindingNotFoundError:
		cmd.displayNotFound()
		return nil
	default:
		return err
	}

	completed, err := shared.WaitForResult(stream, cmd.UI, cmd.Wait)
	switch {
	case err != nil:
		return err
	case completed:
		cmd.UI.DisplayOK()
		return nil
	default:
		cmd.UI.DisplayOK()
		cmd.UI.DisplayText("Unbinding in progress.")
		return nil
	}
}

func (UnbindLocalRouteServiceCommand) Usage() string {
	return `CF_NAME unbind-local-route-service DOMAIN [--hostname HOSTNAME] [--path PATH] SERVICE_INSTANCE [-f]`
}

func (UnbindLocalRouteServiceCommand) Examples() string {
	return `CF_NAME unbind-local-route-service example.com --hostname myapp --path foo myratelimiter`
}

func (cmd UnbindLocalRouteServiceCommand) displayPrompt() (bool, error) {
	delete, err := cmd.UI.DisplayBoolPrompt(
		false,
		"Really unbind local route {{.URL}} from service instance {{.ServiceInstance}}?",
		map[string]interface{}{
			"URL":             desiredURL(cmd.RequiredArgs.Domain, cmd.Hostname, cmd.Path.Path, 0),
			"ServiceInstance": cmd.RequiredArgs.ServiceInstance,
		},
	)
	if err != nil {
		return false, err
	}

	return delete, nil
}

func (cmd UnbindLocalRouteServiceCommand) displayIntro() error {
	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor(
		"Unbinding local route {{.URL}} from service instance {{.ServiceInstance}} in org {{.Org}} / space {{.Space}} as {{.User}}...",
		map[string]interface{}{
			"URL":             desiredURL(cmd.RequiredArgs.Domain, cmd.Hostname, cmd.Path.Path, 0),
			"ServiceInstance": cmd.RequiredArgs.ServiceInstance,
			"User":            user.Name,
			"Space":           cmd.Config.TargetedSpace().Name,
			"Org":             cmd.Config.TargetedOrganization().Name,
		},
	)

	return nil
}

func (cmd UnbindLocalRouteServiceCommand) displayNotFound() {
	cmd.UI.DisplayText(
		"Local route {{.URL}} was not bound to service instance {{.ServiceInstance}}.",
		map[string]interface{}{
			"URL":             desiredURL(cmd.RequiredArgs.Domain, cmd.Hostname, cmd.Path.Path, 0),
			"ServiceInstance": cmd.RequiredArgs.ServiceInstance,
		},
	)
	cmd.UI.DisplayOK()
}
