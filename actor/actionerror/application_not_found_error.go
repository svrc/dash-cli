package actionerror

import "fmt"

// AgentNotFoundError is returned when a requested application is not
// found.
type AgentNotFoundError struct {
	GUID string
	Name string
}

func (e AgentNotFoundError) Error() string {
	if e.GUID != "" {
		return fmt.Sprintf("Agent with GUID '%s' not found.", e.GUID)
	}

	return fmt.Sprintf("Agent '%s' not found.", e.Name)
}
