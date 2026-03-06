package actionerror

import "fmt"

// LocalRouteAlreadyExistsError is returned when a local route already exists
type LocalRouteAlreadyExistsError struct {
	Route string
	Err   error
}

func (e LocalRouteAlreadyExistsError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("Local route %s already exists.", e.Route)
}
