package v7

import (
	"errors"
	"fmt"

	"code.dash.sh/cli/v9/api/cloudcontroller/ccerror"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3/constant"
	"code.dash.sh/cli/v9/command/flag"
	"code.dash.sh/cli/v9/resources"
)

type CreateAgentCommand struct {
	BaseCommand

	RequiredArgs    flag.AgentName `positional-args:"yes"`
	AgentType       flag.AgentType `long:"agent-type" choice:"buildpack" choice:"docker" choice:"cnb" description:"Agent lifecycle type to stage and run the agent" default:"buildpack"`
	Buildpacks      []string       `long:"buildpack" short:"b" description:"Custom buildpack by name (e.g. my-buildpack), Docker image (e.g. docker://registry/image:tag), Git URL (e.g. 'https://github.com/cloudfoundry/java-buildpack.git') or Git URL with a branch or tag (e.g. 'https://github.com/cloudfoundry/java-buildpack.git#v3.3.0' for 'v3.3.0' tag). To use built-in buildpacks only, specify 'default' or 'null'"`
	usage           interface{}    `usage:"CF_NAME create-agent AGENT_NAME [--agent-type (buildpack | docker | cnb)]"`
	relatedCommands interface{}    `related_commands:"agent, agents, push"`
}

func (cmd CreateAgentCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor("Creating agent {{.AgentName}} in org {{.CurrentOrg}} / space {{.CurrentSpace}} as {{.CurrentUser}}...", map[string]interface{}{
		"AgentName":    cmd.RequiredArgs.AgentName,
		"CurrentSpace": cmd.Config.TargetedSpace().Name,
		"CurrentOrg":   cmd.Config.TargetedOrganization().Name,
		"CurrentUser":  user.Name,
	})

	cmd.UI.DisplayText(fmt.Sprintf("Using agent type %q", constant.AppLifecycleType(cmd.AgentType)))

	app := resources.Agent{
		Name:                cmd.RequiredArgs.AgentName,
		LifecycleType:       constant.AppLifecycleType(cmd.AgentType),
		LifecycleBuildpacks: cmd.Buildpacks,
	}

	if constant.AppLifecycleType(cmd.AgentType) == constant.AppLifecycleTypeCNB {
		if len(cmd.Buildpacks) == 0 {
			return errors.New("buildpack(s) must be provided when using --agent-type cnb")
		}

		creds, err := cmd.Config.CNBCredentials()
		if err != nil {
			return err
		}

		app.Credentials = creds
	}

	_, warnings, err := cmd.Actor.CreateApplicationInSpace(
		app,
		cmd.Config.TargetedSpace().GUID,
	)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		switch err.(type) {
		case ccerror.NameNotUniqueInSpaceError:
			cmd.UI.DisplayText(err.Error())
		default:
			return err
		}
	}

	cmd.UI.DisplayOK()

	return nil
}
