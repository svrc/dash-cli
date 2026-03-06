package translatableerror

type NoEligiblePackagesError struct {
	AgentName  string
	BinaryName string
}

func (NoEligiblePackagesError) Error() string {
	return "Agent '{{.AgentName}}' has no eligible packages.\n\nTIP: Use '{{.BinaryName}} packages {{.AgentName}}' to list packages in your agent. Use '{{.BinaryName}} create-package' to create one."
}

func (e NoEligiblePackagesError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":  e.AgentName,
		"BinaryName": e.BinaryName,
	})
}
