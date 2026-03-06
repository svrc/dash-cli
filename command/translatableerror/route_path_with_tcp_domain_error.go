package translatableerror

type LocalRoutePathWithTCPDomainError struct{}

func (LocalRoutePathWithTCPDomainError) Error() string {
	return "The local route is invalid: a local route path cannot be used with a TCP domain."
}

func (e LocalRoutePathWithTCPDomainError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error())
}
