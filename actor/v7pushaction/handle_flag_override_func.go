package v7pushaction

import "code.dash.sh/cli/v9/util/manifestparser"

type HandleFlagOverrideFunc func(manifest manifestparser.Manifest, overrides FlagOverrides) (manifestparser.Manifest, error)
