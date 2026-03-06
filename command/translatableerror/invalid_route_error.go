package translatableerror

type InvalidLocalRouteError struct {
	Route string
}

func (InvalidLocalRouteError) Error() string {
	return "The local route '{{.Route}}' is not a properly formed local route URL"
}

func (e InvalidLocalRouteError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{"Route": e.Route})
}
