package translatableerror

import "fmt"

type StagingFailedNoAgentDetectedError struct {
	Message    string
	BinaryName string
}

func (StagingFailedNoAgentDetectedError) Error() string {
	return "Error staging agent: {{.Message}}\n\nTIP: Use '{{.BuildpackCommand}}' to see a list of supported buildpacks."
}

func (e StagingFailedNoAgentDetectedError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"Message":          e.Message,
		"BuildpackCommand": fmt.Sprintf("%s buildpacks", e.BinaryName),
	})
}
