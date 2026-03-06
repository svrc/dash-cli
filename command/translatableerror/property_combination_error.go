package translatableerror

import (
	"strings"
)

type PropertyCombinationError struct {
	AgentName  string
	Properties []string
}

func (e PropertyCombinationError) Error() string {
	return "Agent {{.AgentName}} cannot use the combination of properties: {{.Properties}}"
}

func (e PropertyCombinationError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":  e.AgentName,
		"Properties": strings.Join(e.Properties, ", "),
	})
}
