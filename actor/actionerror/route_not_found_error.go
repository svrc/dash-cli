package actionerror

import "fmt"

// LocalRouteNotFoundError is returned when a local route cannot be found
type LocalRouteNotFoundError struct {
	Host       string
	DomainName string
	Path       string
	Port       int
}

func (e LocalRouteNotFoundError) Error() string {
	switch e.Port {
	case 0:
		return fmt.Sprintf("Local route with host '%s', domain '%s', and path '%s' not found.", e.Host, e.DomainName, e.path())
	default:
		return fmt.Sprintf("Local route with domain '%s' and port %d not found.", e.DomainName, e.Port)
	}
}

func (e LocalRouteNotFoundError) path() string {
	if e.Path == "" {
		return "/"
	}
	return e.Path
}
