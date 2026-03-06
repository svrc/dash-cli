package v7

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/command/flag"
)

type DeleteCommand struct {
	BaseCommand

	RequiredArgs       flag.AgentName `positional-args:"yes"`
	Force              bool           `short:"f" description:"Force deletion without confirmation"`
	DeleteMappedRoutes bool           `short:"r" description:"Also delete any mapped routes"`
	usage              interface{}    `usage:"CF_NAME delete AGENT_NAME [-r] [-f]"`
	relatedCommands    interface{}    `related_commands:"agents, scale, stop"`
}

func (cmd DeleteCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	currentUser, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	if !cmd.Force {
		prompt := "Really delete the agent {{.AgentName}}?"
		if cmd.DeleteMappedRoutes {
			prompt = "Really delete the agent {{.AgentName}} and associated routes?"
			cmd.UI.DisplayText("Deleting the agent and associated routes will make agents with this route, in any org, unreachable.")
		}

		response, promptErr := cmd.UI.DisplayBoolPrompt(false, prompt, map[string]interface{}{
			"AgentName": cmd.RequiredArgs.AgentName,
		})

		if promptErr != nil {
			return promptErr
		}

		if !response {
			cmd.UI.DisplayText("Agent '{{.AgentName}}' has not been deleted.", map[string]interface{}{
				"AgentName": cmd.RequiredArgs.AgentName,
			})
			return nil
		}
	}

	cmd.UI.DisplayTextWithFlavor("Deleting agent {{.AgentName}} in org {{.OrgName}} / space {{.SpaceName}} as {{.Username}}...", map[string]interface{}{
		"AgentName": cmd.RequiredArgs.AgentName,
		"OrgName":   cmd.Config.TargetedOrganization().Name,
		"SpaceName": cmd.Config.TargetedSpace().Name,
		"Username":  currentUser.Name,
	})

	warnings, err := cmd.Actor.DeleteApplicationByNameAndSpace(
		cmd.RequiredArgs.AgentName,
		cmd.Config.TargetedSpace().GUID,
		cmd.DeleteMappedRoutes,
	)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		switch err.(type) {
		case actionerror.AgentNotFoundError:
			cmd.UI.DisplayWarning("Agent '{{.AgentName}}' does not exist.", map[string]interface{}{
				"AgentName": cmd.RequiredArgs.AgentName,
			})
		case actionerror.LocalRouteBoundToMultipleAgentsError:
			cmd.UI.DeferText(
				"\nTIP: Run 'dash delete {{.AgentName}}' to delete the agent and 'dash delete-local-route' to delete the route.",
				map[string]interface{}{
					"AgentName": cmd.RequiredArgs.AgentName,
				},
			)
			return err
		default:
			return err
		}
	}

	cmd.UI.DisplayOK()

	return nil
}
