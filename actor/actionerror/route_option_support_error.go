package actionerror

import "fmt"

// LocalRouteOptionSupportError is returned when local route options are not supported
type LocalRouteOptionSupportError struct {
	ErrorText string
}

func (e LocalRouteOptionSupportError) Error() string {
	return fmt.Sprintf("Local route option support: '%s'", e.ErrorText)
}
