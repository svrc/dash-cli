package actionerror

import (
	"fmt"

	"code.dash.sh/cli/v9/resources"
)

type ServiceInstanceTypeError struct {
	Name         string
	RequiredType resources.ServiceInstanceType
}

func (e ServiceInstanceTypeError) Error() string {
	return fmt.Sprintf("The service instance '%s' is not %s", e.Name, e.RequiredType)
}
