package common

import "code.dash.sh/cli/v9/command"

type VersionCommand struct {
	usage  interface{} `usage:"CF_NAME version\n\n   'dash -v' and 'dash --version' are also accepted."`
	UI     command.UI
	Config command.Config
}

func (cmd *VersionCommand) Setup(config command.Config, ui command.UI) error {
	cmd.UI = ui
	cmd.Config = config
	return nil
}

func (cmd VersionCommand) Execute(args []string) error {
	cmd.UI.DisplayText("{{.BinaryName}} version {{.VersionString}}",
		map[string]interface{}{
			"BinaryName":    cmd.Config.BinaryName(),
			"VersionString": cmd.Config.BinaryVersion(),
		})

	return nil
}
