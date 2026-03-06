package v7pushaction

import (
	"code.dash.sh/cli/v9/util/manifestparser"
)

func HandleDefaultLocalRouteOverride(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error) {
	for i := range manifest.Applications {
		if manifest.Applications[i].RandomRoute || manifest.Applications[i].NoRoute {
			continue
		}
		manifest.Applications[i].DefaultRoute = true
	}

	return manifest, nil
}
