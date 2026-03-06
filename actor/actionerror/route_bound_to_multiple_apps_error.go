package actionerror

import "fmt"

// RouteBoundToMultipleAppsError is returned when a route is mapped to more than one app
type RouteBoundToMultipleAppsError struct {
	AgentName string
	RouteURL  string
}

func (e RouteBoundToMultipleAppsError) Error() string {
	return fmt.Sprintf("Agent '%s' was not deleted because route '%s' is mapped to more than one agent.", e.AgentName, e.RouteURL)
}
