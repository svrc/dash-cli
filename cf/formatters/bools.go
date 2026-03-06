package formatters

import (
	. "code.dash.sh/cli/v9/cf/i18n"
)

func Allowed(allowed bool) string {
	if allowed {
		return T("allowed")
	}
	return T("disallowed")
}
