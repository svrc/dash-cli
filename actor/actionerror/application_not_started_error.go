package actionerror

import "fmt"

// AgentNotStartedError is returned when trying to ssh to an application that is not STARTED.
type AgentNotStartedError struct {
	Name string
}

func (e AgentNotStartedError) Error() string {
	return fmt.Sprintf("Agent '%s' is not in the STARTED state", e.Name)
}
