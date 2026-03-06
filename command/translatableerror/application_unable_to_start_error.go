package translatableerror

type AgentUnableToStartError struct {
	AgentName  string
	BinaryName string
}

func (AgentUnableToStartError) Error() string {
	return "Start unsuccessful\n\nTIP: use '{{.BinaryName}} logs {{.AgentName}} --recent' for more information"
}

func (e AgentUnableToStartError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":  e.AgentName,
		"BinaryName": e.BinaryName,
	})
}
