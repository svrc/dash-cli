package translatableerror

type AgentNotFoundInManifestError struct {
	Name string
}

func (AgentNotFoundInManifestError) Error() string {
	return "Could not find agent named '{{.AgentName}}' in manifest"
}

func (e AgentNotFoundInManifestError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName": e.Name,
	})
}
