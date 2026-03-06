package requirements

import (
	"fmt"

	"errors"

	"code.dash.sh/cli/v9/cf"
	"code.dash.sh/cli/v9/cf/configuration/coreconfig"
	. "code.dash.sh/cli/v9/cf/i18n"
	"code.dash.sh/cli/v9/cf/terminal"
)

type APIEndpointRequirement struct {
	config coreconfig.Reader
}

func NewAPIEndpointRequirement(config coreconfig.Reader) APIEndpointRequirement {
	return APIEndpointRequirement{config}
}

func (req APIEndpointRequirement) Execute() error {
	if req.config.APIEndpoint() == "" {
		loginTip := terminal.CommandColor(fmt.Sprintf("%s login", cf.Name))
		apiTip := terminal.CommandColor(fmt.Sprintf("%s api", cf.Name))
		return errors.New(T("No API endpoint set. Use '{{.LoginTip}}' or '{{.APITip}}' to target an endpoint.",
			map[string]interface{}{
				"LoginTip": loginTip,
				"APITip":   apiTip,
			}))
	}

	return nil
}
