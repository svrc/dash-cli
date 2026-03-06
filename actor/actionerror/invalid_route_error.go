package actionerror

import "fmt"

// InvalidLocalRouteError is returned when a local route is provided that isn't properly
// formed URL.
type InvalidLocalRouteError struct {
	Route string
}

func (err InvalidLocalRouteError) Error() string {
	return fmt.Sprintf("Local route '%s' is not parsable by URI", err.Route)
}
