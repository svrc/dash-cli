package actionerror

import "fmt"

type AgentNotFoundInManifestError struct {
	Name string
}

func (e AgentNotFoundInManifestError) Error() string {
	return fmt.Sprintf("specified agent: %s not found in manifest", e.Name)
}
