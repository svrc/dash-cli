package actionerror

import "fmt"

// LocalRouteDestinationNotFoundError is returned when a local route destination cannot be found
type LocalRouteDestinationNotFoundError struct {
	AppGUID     string
	ProcessType string
	RouteGUID   string
}

func (e LocalRouteDestinationNotFoundError) Error() string {
	return fmt.Sprintf(
		"Destination with agent guid '%s' and process type '%s' for local route with guid '%s' not found.",
		e.AppGUID,
		e.ProcessType,
		e.RouteGUID,
	)
}
