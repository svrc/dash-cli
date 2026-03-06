package internal

var CommonHelpCategoryList = []HelpCategory{
	{
		CategoryName: "Before getting started:",
		CommandList: [][]string{
			{"config", "login", "target"},
			{"help", "logout", ""},
		},
	},

	{
		CategoryName: "Agent lifecycle:",
		CommandList: [][]string{
			{"agents", "run-task", "events"},
			{"push", "logs", "set-env"},
			{"start", "ssh", "create-agent-manifest"},
			{"stop", "agent", "delete"},
			{"restart", "env", "apply-manifest"},
			{"restage", "scale", "revisions"},
		},
	},

	{
		CategoryName: "Services integration:",
		CommandList: [][]string{
			{"marketplace", "create-user-provided-service"},
			{"services", "update-user-provided-service"},
			{"create-service", "create-service-key"},
			{"update-service", "delete-service-key"},
			{"delete-service", "service-keys"},
			{"service", "service-key"},
			{"bind-service", "bind-local-route-service"},
			{"unbind-service", "unbind-local-route-service"},
		},
	},

	{
		CategoryName: "Local route and domain management:",
		CommandList: [][]string{
			{"local-routes", "delete-local-route", "create-private-domain"},
			{"domains", "map-local-route", ""},
			{"create-local-route", "unmap-local-route", ""},
		},
	},

	{
		CategoryName: "Space management:",
		CommandList: [][]string{
			{"spaces", "create-space", "set-space-role"},
			{"space-users", "delete-space", "unset-space-role"},
			{"apply-manifest", "", ""},
		},
	},

	{
		CategoryName: "Org management:",
		CommandList: [][]string{
			{"orgs", "set-org-role"},
			{"org-users", "unset-org-role"},
		},
	},

	{
		CategoryName: "CLI plugin management:",
		CommandList: [][]string{
			{"plugins", "add-plugin-repo", "repo-plugins"},
			{"install-plugin", "list-plugin-repos", ""},
		},
	},
}
