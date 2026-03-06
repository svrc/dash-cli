package v7

type DeleteOrphanedLocalRoutesCommand struct {
	BaseCommand

	usage           interface{} `usage:"CF_NAME delete-orphaned-local-routes [-f]\n"`
	Force           bool        `short:"f" description:"Force deletion without confirmation"`
	relatedCommands interface{} `related_commands:"delete-local-route, local-routes"`
}

func (cmd DeleteOrphanedLocalRoutesCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(true, true)
	if err != nil {
		return err
	}

	_, err = cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	if !cmd.Force {
		response, promptErr := cmd.UI.DisplayBoolPrompt(false, "Really delete orphaned local routes?")

		if promptErr != nil {
			return promptErr
		}

		if !response {
			cmd.UI.DisplayText("Local routes have not been deleted.")
			return nil
		}
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}
	cmd.UI.DisplayTextWithFlavor("Deleting orphaned local routes as {{.userName}}...",
		map[string]interface{}{
			"userName": user.Name,
		})

	warnings, err := cmd.Actor.DeleteOrphanedLocalRoutes(cmd.Config.TargetedSpace().GUID)

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	cmd.UI.DisplayOK()
	return nil
}
