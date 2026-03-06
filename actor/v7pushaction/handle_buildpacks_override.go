package v7pushaction

import (
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleBuildpacksOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if len(overrides.Buildpacks) > 0 {
		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAgentsError{}
		}

		if manifest.Applications[0].Docker != nil {
			return manifest, translatableerror.ArgumentManifestMismatchError{
				Arg:              "--buildpack, -b",
				ManifestProperty: "docker",
			}
		}
		app := manifest.GetFirstApp()

		if overrides.Buildpacks[0] == "null" || overrides.Buildpacks[0] == "default" {
			app.SetBuildpacks([]string{})
		} else {
			app.SetBuildpacks(overrides.Buildpacks)
		}
	}

	return manifest, nil
}
