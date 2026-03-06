package actionerror

type LocalRoutePathWithTCPDomainError struct {
}

func (LocalRoutePathWithTCPDomainError) Error() string {
	return "cannot use provided local route path with a TCP domain"
}
