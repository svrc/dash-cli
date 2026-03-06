package actionerror

type TCPLocalRouteOptionsNotProvidedError struct {
	Domain string
}

func (e TCPLocalRouteOptionsNotProvidedError) Error() string {
	return "The local route is invalid: For TCP local routes you must specify a port or request a random one."
}
