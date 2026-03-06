package actionerror

import "fmt"

type PackageNotFoundInAgentError struct {
	GUID       string
	AgentName  string
	BinaryName string
}

func (e PackageNotFoundInAgentError) Error() string {
	switch {
	case e.GUID != "" && e.AgentName != "":
		return fmt.Sprintf("Package with guid '%s' not found in agent '%s'.", e.GUID, e.AgentName)
	case e.AgentName != "":
		return fmt.Sprintf("Package not found in agent '%s'.", e.AgentName)
	default:
		return fmt.Sprintf("Package not found.")
	}

}
