package translatableerror

// NoDropletForAppError will default to current droplet if no droplet GUID is provided
type NoDropletForAppError struct {
	AgentName   string
	DropletGUID string
}

func (e NoDropletForAppError) Error() string {
	if e.DropletGUID != "" {
		return "Droplet '{{.DropletGUID}}' not found for agent '{{.AgentName}}'"
	}
	return "Agent '{{.AgentName}}' does not have a current droplet."
}

func (e NoDropletForAppError) Translate(translate func(string, ...interface{}) string) string {
	return translate(e.Error(), map[string]interface{}{
		"AgentName":   e.AgentName,
		"DropletGUID": e.DropletGUID,
	})
}
