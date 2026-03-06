package actionerror

import "fmt"

type NoEligiblePackagesError struct {
	AgentName  string
	BinaryName string
}

func (e NoEligiblePackagesError) Error() string {
	switch {
	case e.AgentName != "":
		return fmt.Sprintf("Agent '%s' has no eligible packages.", e.AgentName)
	default:
		return fmt.Sprintf("No eligible packages available for agent.")
	}

}
