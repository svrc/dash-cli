package ccerror

import "fmt"

// AgentNotFoundError is returned when an endpoint cannot find the
// specified application
type AgentNotFoundError struct {
	Name string
}

func (e AgentNotFoundError) Error() string {
	if e.Name != "" {
		return fmt.Sprintf("Agent '%s' not found.", e.Name)
	}

	return "Agent not found"
}
