package flag

import flags "github.com/jessevdk/go-flags"

type AgentType string

func (AgentType) Complete(prefix string) []flags.Completion {
	return completions([]string{"buildpack", "docker", "cnb"}, prefix, false)
}
