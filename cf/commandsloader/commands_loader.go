package commandsloader

import (
	"code.dash.sh/cli/v9/cf/commands"
	"code.dash.sh/cli/v9/cf/commands/application"
	"code.dash.sh/cli/v9/cf/commands/buildpack"
	"code.dash.sh/cli/v9/cf/commands/domain"
	"code.dash.sh/cli/v9/cf/commands/environmentvariablegroup"
	"code.dash.sh/cli/v9/cf/commands/featureflag"
	"code.dash.sh/cli/v9/cf/commands/organization"
	"code.dash.sh/cli/v9/cf/commands/plugin"
	"code.dash.sh/cli/v9/cf/commands/pluginrepo"
	"code.dash.sh/cli/v9/cf/commands/quota"
	"code.dash.sh/cli/v9/cf/commands/route"
	"code.dash.sh/cli/v9/cf/commands/routergroups"
	"code.dash.sh/cli/v9/cf/commands/securitygroup"
	"code.dash.sh/cli/v9/cf/commands/service"
	"code.dash.sh/cli/v9/cf/commands/serviceaccess"
	"code.dash.sh/cli/v9/cf/commands/serviceauthtoken"
	"code.dash.sh/cli/v9/cf/commands/servicebroker"
	"code.dash.sh/cli/v9/cf/commands/servicekey"
	"code.dash.sh/cli/v9/cf/commands/space"
	"code.dash.sh/cli/v9/cf/commands/spacequota"
	"code.dash.sh/cli/v9/cf/commands/user"
)

/*******************
This package make a reference to all the command packages
in cf/commands/..., so all init() in the directories will
get initialized

* Any new command packages must be included here for init() to get called
********************/

func Load() {
	_ = commands.API{}
	_ = application.ListApps{}
	_ = buildpack.ListBuildpacks{}
	_ = domain.CreateDomain{}
	_ = environmentvariablegroup.RunningEnvironmentVariableGroup{}
	_ = featureflag.ShowFeatureFlag{}
	_ = organization.ListOrgs{}
	_ = plugin.Plugins{}
	_ = pluginrepo.RepoPlugins{}
	_ = quota.CreateQuota{}
	_ = route.CreateRoute{}
	_ = routergroups.RouterGroups{}
	_ = securitygroup.ShowSecurityGroup{}
	_ = service.ShowService{}
	_ = serviceauthtoken.ListServiceAuthTokens{}
	_ = serviceaccess.ServiceAccess{}
	_ = servicebroker.ListServiceBrokers{}
	_ = servicekey.ServiceKey{}
	_ = space.CreateSpace{}
	_ = spacequota.SpaceQuota{}
	_ = user.CreateUser{}
}
