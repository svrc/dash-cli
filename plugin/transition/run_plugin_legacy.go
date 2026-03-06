package plugin_transition

import (
	"os"

	"code.dash.sh/cli/v9/cf/cmd"
	"code.dash.sh/cli/v9/command"
	"code.dash.sh/cli/v9/util/configv3"
)

func RunPlugin(plugin configv3.Plugin, _ command.UI) error {
	// ugly workaround to maintain v7 api in v7 main
	plugin = configv3.Plugin{}
	cmd.Main(os.Getenv("DASH_TRACE"), os.Args)
	return nil
}
