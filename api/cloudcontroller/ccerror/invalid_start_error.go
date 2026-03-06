package ccerror

type InvalidStartError struct {
}

func (e InvalidStartError) Error() string {
	return "Agent cannot start without a package to stage or a droplet to run."
}
