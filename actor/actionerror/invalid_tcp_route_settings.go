package actionerror

import "fmt"

type InvalidTCPLocalRouteSettings struct {
	Domain string
}

func (e InvalidTCPLocalRouteSettings) Error() string {
	return fmt.Sprintln("Invalid TCP settings for", e.Domain)
}
