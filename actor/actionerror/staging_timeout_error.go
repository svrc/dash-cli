package actionerror

import (
	"fmt"
	"time"
)

// StagingTimeoutError is returned when staging timeout is reached waiting for
// an application to stage.
type StagingTimeoutError struct {
	AgentName string
	Timeout   time.Duration
}

func (e StagingTimeoutError) Error() string {
	return fmt.Sprintf("Timed out waiting for agent '%s' to stage", e.AgentName)
}
