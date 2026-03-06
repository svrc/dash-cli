package v7pushaction

import (
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleStrategyOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if overrides.Strategy != "" {
		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAgentsError{}
		}
	}

	return manifest, nil
}
