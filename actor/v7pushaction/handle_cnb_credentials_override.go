package v7pushaction

import (
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleCNBCredentialsOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if overrides.CNBCredentials != nil {
		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAgentsError{}
		}

		app := manifest.GetFirstApp()
		if app.RemainingManifestFields == nil {
			app.RemainingManifestFields = map[string]interface{}{}
		}

		app.RemainingManifestFields["cnb-credentials"] = overrides.CNBCredentials
	}

	return manifest, nil
}
