package v7pushaction

import (
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleNoLocalRouteOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if overrides.NoRoute {
		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAgentsError{}
		}

		app := manifest.GetFirstApp()
		app.NoRoute = true
	}

	return manifest, nil
}
