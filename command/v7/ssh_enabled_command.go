package v7

import (
	"code.dash.sh/cli/v9/command/flag"
)

type SSHEnabledCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	usage           interface{}    `usage:"CF_NAME ssh-enabled AGENT_NAME"`
	relatedCommands interface{}    `related_commands:"enable-ssh, space-ssh-allowed, ssh"`
}

func (cmd *SSHEnabledCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	ccv3SSHEnabled, warnings, err := cmd.Actor.GetSSHEnabledByAppName(cmd.RequiredArgs.AgentName, cmd.Config.TargetedSpace().GUID)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	if ccv3SSHEnabled.Enabled {
		cmd.UI.DisplayTextWithFlavor("ssh support is enabled for agent '{{.AgentName}}'.", map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
		})
	} else {
		cmd.UI.DisplayTextWithFlavor("ssh support is disabled for agent '{{.AgentName}}'.", map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
		})
		cmd.UI.DisplayText(ccv3SSHEnabled.Reason)
	}

	return nil
}
