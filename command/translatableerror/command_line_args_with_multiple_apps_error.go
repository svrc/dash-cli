package translatableerror

type CommandLineArgsWithMultipleAgentsError struct {
}

func (CommandLineArgsWithMultipleAgentsError) Error() string {
	return "Incorrect Usage: Command line flags (except -f and --no-start) cannot be applied when pushing multiple agents from a manifest file."
}

func (e CommandLineArgsWithMultipleAgentsError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error())
}
