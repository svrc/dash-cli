package v7

import (
	"fmt"
	"os"
	"path/filepath"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/command/translatableerror"
)

type DownloadDropletCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	Droplet         string         `long:"droplet" description:"The guid of the droplet to download (default: agent's current droplet)."`
	Path            string         `long:"path" short:"p" description:"File path to download droplet to (default: current working directory)."`
	usage           interface{}    `usage:"CF_NAME download-droplet AGENT_NAME [--droplet DROPLET_GUID] [--path /path/to/droplet.tgz]"`
	relatedCommands interface{}    `related_commands:"agents, droplets, push, set-droplet"`
}

func (cmd DownloadDropletCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	var (
		rawDropletBytes []byte
		dropletGUID     string
		warnings        v7action.Warnings
	)

	if cmd.Droplet != "" {
		dropletGUID = cmd.Droplet

		cmd.UI.DisplayTextWithFlavor("Downloading droplet {{.DropletGUID}} for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
			"DropletGUID": dropletGUID,
			"AgentName":   cmd.RequiredArgs.AgentName,
			"OrgName":     cmd.Config.TargetedOrganization().Name,
			"SpaceName":   cmd.Config.TargetedSpace().Name,
			"Username":    user.Name,
		})

		rawDropletBytes, warnings, err = cmd.Actor.DownloadDropletByGUIDAndAppName(dropletGUID, cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	} else {
		cmd.UI.DisplayTextWithFlavor("Downloading current droplet for agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
			"OrgName":   cmd.Config.TargetedOrganization().Name,
			"SpaceName": cmd.Config.TargetedSpace().Name,
			"Username":  user.Name,
		})

		rawDropletBytes, dropletGUID, warnings, err = cmd.Actor.DownloadCurrentDropletByAppName(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	}

	cmd.UI.DisplayWarnings(warnings)

	if err != nil {
		if _, ok := err.(actionerror.DropletNotFoundError); ok {
			return translatableerror.NoDropletForAppError{AgentName: cmd.RequiredArgs.AgentName, DropletGUID: cmd.Droplet}
		}
		return err
	}

	var pathToDroplet string

	if cmd.Path == "" {
		currentDir, err := os.Getwd()
		if err != nil {
			return err
		}

		pathToDroplet = filepath.Join(currentDir, fmt.Sprintf("droplet_%s.tgz", dropletGUID))
	} else {
		stats, err := os.Stat(cmd.Path)

		if err == nil && stats.IsDir() {
			pathToDroplet = filepath.Join(cmd.Path, fmt.Sprintf("droplet_%s.tgz", dropletGUID))
		} else {
			pathToDroplet = cmd.Path
		}
	}

	err = os.WriteFile(pathToDroplet, rawDropletBytes, 0666)
	if err != nil {
		return translatableerror.DropletFileError{Err: err}
	}

	cmd.UI.DisplayText("Droplet downloaded successfully at {{.FilePath}}", map[string]interface{}{
		"FilePath": pathToDroplet,
	})
	cmd.UI.DisplayOK()

	return nil
}
