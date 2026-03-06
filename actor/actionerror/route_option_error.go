package actionerror

import "fmt"

// LocalRouteOptionError is returned when a local route option was specified in the wrong format
type LocalRouteOptionError struct {
	Name       string
	Host       string
	DomainName string
	Path       string
}

func (e LocalRouteOptionError) Error() string {
	return fmt.Sprintf("Local route option '%s' for local route with host '%s', domain '%s', and path '%s' was specified incorrectly. Please use key-value pair format key=value.", e.Name, e.Host, e.DomainName, e.path())
}

func (e LocalRouteOptionError) path() string {
	if e.Path == "" {
		return "/"
	}
	return e.Path
}
