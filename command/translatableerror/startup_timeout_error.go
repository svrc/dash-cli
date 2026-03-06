package translatableerror

type StartupTimeoutError struct {
	AgentName  string
	BinaryName string
}

func (StartupTimeoutError) Error() string {
	return "Start agent timeout\n\nTIP: Agent must be listening on the right port. Instead of hard coding the port, use the $PORT environment variable.\n\nUse '{{.BinaryName}} logs {{.AgentName}} --recent' for more information"
}

func (e StartupTimeoutError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":  e.AgentName,
		"BinaryName": e.BinaryName,
	})
}
