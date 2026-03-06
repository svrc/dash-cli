package actionerror

import "fmt"

// LocalRouteBoundToMultipleAgentsError is returned when a local route is mapped to more than one app
type LocalRouteBoundToMultipleAgentsError struct {
	AgentName string
	RouteURL  string
}

func (e LocalRouteBoundToMultipleAgentsError) Error() string {
	return fmt.Sprintf("Agent '%s' was not deleted because local route '%s' is mapped to more than one agent.", e.AgentName, e.RouteURL)
}
