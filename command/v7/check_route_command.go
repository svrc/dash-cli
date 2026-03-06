package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type CheckLocalRouteCommand struct {
	BaseCommand

	RequiredArgs    flag.Domain      `positional-args:"yes"`
	Hostname        string           `long:"hostname" short:"n" description:"Hostname used to identify the HTTP local route"`
	Path            flag.V7RoutePath `long:"path" description:"Path used to identify the HTTP local route"`
	Port            int              `long:"port" description:"Port used to identify the TCP local route"`
	relatedCommands interface{}      `related_commands:"create-local-route, delete-local-route, local-routes"`
}

func (cmd CheckLocalRouteCommand) Usage() string {
	return `
Check an HTTP local route:
   CF_NAME check-local-route DOMAIN [--hostname HOSTNAME] [--path PATH]

Check a TCP local route:
   CF_NAME check-local-route DOMAIN --port PORT`
}

func (cmd CheckLocalRouteCommand) Examples() string {
	return `
CF_NAME check-local-route example.com                      # example.com
CF_NAME check-local-route example.com -n myhost --path foo # myhost.example.com/foo
CF_NAME check-local-route example.com --path foo           # example.com/foo
CF_NAME check-local-route example.com --port 5000          # example.com:5000`
}

func (cmd CheckLocalRouteCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, false)
	if err != nil {
		return err
	}

	_, err = cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayText("Checking for local route...")

	path := cmd.Path.Path
	matches, warnings, err := cmd.Actor.CheckRoute(cmd.RequiredArgs.Domain, cmd.Hostname, path, cmd.Port)
	cmd.UI.DisplayWarnings(warnings)

	if err != nil {
		return err
	}

	formatParams := map[string]interface{}{
		"URL": desiredURL(cmd.RequiredArgs.Domain, cmd.Hostname, path, cmd.Port),
	}

	if matches {
		cmd.UI.DisplayText("Local route '{{.URL}}' does exist.", formatParams)
	} else {
		cmd.UI.DisplayText("Local route '{{.URL}}' does not exist.", formatParams)
	}

	cmd.UI.DisplayOK()

	return nil
}
