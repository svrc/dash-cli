package translatableerror

type TCPLocalRouteOptionsNotProvidedError struct {
}

func (e TCPLocalRouteOptionsNotProvidedError) Error() string {
	return "The local route is invalid: For TCP local routes you must specify a port or request a random one."
}

func (e TCPLocalRouteOptionsNotProvidedError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), nil)
}
