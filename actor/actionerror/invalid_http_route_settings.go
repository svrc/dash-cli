package actionerror

import "fmt"

type InvalidHTTPLocalRouteSettings struct {
	Domain string
}

func (e InvalidHTTPLocalRouteSettings) Error() string {
	return fmt.Sprintln("Invalid HTTP settings for", e.Domain)
}
