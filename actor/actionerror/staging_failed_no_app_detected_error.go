package actionerror

// StagingFailedNoAgentDetectedError is returned when staging an application fails.
type StagingFailedNoAgentDetectedError struct {
	Reason string
}

func (e StagingFailedNoAgentDetectedError) Error() string {
	return e.Reason
}
