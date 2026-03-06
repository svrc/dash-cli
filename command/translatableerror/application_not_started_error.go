package translatableerror

type AgentNotStartedError struct {
	Name string
}

func (AgentNotStartedError) Error() string {
	return "Agent '{{.AgentName}}' is not in the STARTED state"
}

func (e AgentNotStartedError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName": e.Name,
	})
}
