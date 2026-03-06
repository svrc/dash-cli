package v7pushaction

import (
	"code.dash.sh/cli/v9/cf/errors"
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleAppNameOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if manifest.ContainsMultipleApps() && manifest.HasAppWithNoName() {
		return manifest, errors.New("Found an application with no name specified.")
	}

	if overrides.AgentName != "" {
		newApps := make([]manifestparser.Agent, 1)

		foundApp := false
		for _, app := range manifest.Applications {
			if app.Name == overrides.AgentName {
				newApps[0] = app
				foundApp = true
				break
			}
		}

		if !foundApp {
			if len(manifest.Applications) == 1 {
				manifest.Applications[0].Name = overrides.AgentName
				return manifest, nil
			}

			return manifest, manifestparser.AppNotInManifestError{Name: overrides.AgentName}
		}

		manifest.Applications = newApps
	} else if manifest.HasAppWithNoName() {
		return manifest, translatableerror.AgentNameOrManifestRequiredError{}
	}

	return manifest, nil
}
