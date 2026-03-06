package translatableerror

type AgentNotFoundError struct {
	GUID string
	Name string
}

func (e AgentNotFoundError) Error() string {
	if e.GUID != "" {
		return "Agent with GUID {{.GUID}} not found."
	}
	return "Agent '{{.AgentName}}' not found."
}

func (e AgentNotFoundError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"GUID":      e.GUID,
		"AgentName": e.Name,
	})
}
