package translatableerror

type PackageNotFoundInAgentError struct {
	AgentName  string
	BinaryName string
}

func (PackageNotFoundInAgentError) Error() string {
	return "Package not found in agent '{{.AgentName}}'.\n\nTIP: Use '{{.BinaryName}} packages {{.AgentName}}' to list packages in your agent. Use '{{.BinaryName}} create-package' to create one."
}

func (e PackageNotFoundInAgentError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":  e.AgentName,
		"BinaryName": e.BinaryName,
	})
}
