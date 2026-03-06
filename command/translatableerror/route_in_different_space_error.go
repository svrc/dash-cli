package translatableerror

type LocalRouteInDifferentSpaceError struct {
	Route string
}

func (e LocalRouteInDifferentSpaceError) Error() string {
	return "The agent cannot be mapped to local route {{.URL}} because the local route exists in a different space."
}

func (e LocalRouteInDifferentSpaceError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"URL": e.Route,
	})
}
