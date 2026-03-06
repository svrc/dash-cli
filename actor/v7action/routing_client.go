package v7action

import "code.dash.sh/cli/v9/api/router"

//go:generate go run github.com/maxbrunsfeld/counterfeiter/v6 . RoutingClient

type RoutingClient interface {
	GetRouterGroups() ([]router.RouterGroup, error)
	GetRouterGroupByName(name string) (router.RouterGroup, error)
}
