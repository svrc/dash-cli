package translatableerror

// AgentNameOrManifestRequiredError represent an error caused by using two
// command line arguments that cannot be used together.
type AgentNameOrManifestRequiredError struct {
	Args []string
}

func (AgentNameOrManifestRequiredError) DisplayUsage() {}

func (AgentNameOrManifestRequiredError) Error() string {
	return "Incorrect Usage: The push command requires an agent name. The agent name can be supplied as an argument or with a manifest.yml file."
}

func (e AgentNameOrManifestRequiredError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error())
}
