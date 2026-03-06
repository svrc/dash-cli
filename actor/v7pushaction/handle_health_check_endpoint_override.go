package v7pushaction

import (
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3/constant"
	"code.dash.sh/cli/v9/command/translatableerror"
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleHealthCheckEndpointOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	if overrides.HealthCheckEndpoint != "" {

		if manifest.ContainsMultipleApps() {
			return manifest, translatableerror.CommandLineArgsWithMultipleAgentsError{}
		}

		var healthCheckType constant.HealthCheckType

		webProcess := manifest.GetFirstAppWebProcess()
		if webProcess != nil {
			webProcess.HealthCheckEndpoint = overrides.HealthCheckEndpoint
			healthCheckType = webProcess.HealthCheckType
		} else {
			app := manifest.GetFirstApp()
			app.HealthCheckEndpoint = overrides.HealthCheckEndpoint
			healthCheckType = app.HealthCheckType
		}

		if healthCheckType != "" && healthCheckType != constant.HTTP {
			return manifest, translatableerror.ArgumentManifestMismatchError{
				Arg:              "--endpoint",
				ManifestProperty: "health-check-type",
				ManifestValue:    string(healthCheckType),
			}
		}
	}

	return manifest, nil
}
