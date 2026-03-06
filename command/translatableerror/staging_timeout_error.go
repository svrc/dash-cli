package translatableerror

import "time"

type StagingTimeoutError struct {
	AgentName string
	Timeout   time.Duration
}

func (StagingTimeoutError) Error() string {
	return `Error staging agent {{.AgentName}}: timed out after {{.Timeout}} minute(s)`
}

func (e StagingTimeoutError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName": e.AgentName,
		"Timeout":   e.Timeout.Minutes(),
	})
}
