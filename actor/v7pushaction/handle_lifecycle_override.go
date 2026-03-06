package v7pushaction

import (
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleLifecycleOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if overrides.Lifecycle != "" {
		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAppsError{}
		}

		app := manifest.GetFirstApp()
		app.Lifecycle = overrides.Lifecycle
	}

	return manifest, nil
}
