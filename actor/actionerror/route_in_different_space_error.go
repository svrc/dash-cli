package actionerror

// LocalRouteInDifferentSpaceError is returned when the local route exists in a different
// space than the one requesting it.
type LocalRouteInDifferentSpaceError struct {
	Route string
}

func (LocalRouteInDifferentSpaceError) Error() string {
	return "local route registered to another space"
}
