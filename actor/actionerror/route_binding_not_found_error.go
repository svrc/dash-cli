package actionerror

type LocalRouteBindingNotFoundError struct{}

func (e LocalRouteBindingNotFoundError) Error() string {
	return "Local route binding not found."
}
