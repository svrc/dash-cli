package v7pushaction

import (
	"code.dash.sh/cli/v9/actor/v7action"
	log "github.com/sirupsen/logrus"
)

func (actor Actor) StopApplication(pushPlan PushPlan, eventStream chan<- *PushEvent, progressBar ProgressBar) (PushPlan, Warnings, error) {
	var warnings v7action.Warnings
	var err error

	log.Info("Stopping Agent")
	eventStream <- &PushEvent{Plan: pushPlan, Event: StoppingApplication}
	warnings, err = actor.V7Actor.StopApplication(pushPlan.Agent.GUID)
	if err != nil {
		return pushPlan, Warnings(warnings), err
	}
	eventStream <- &PushEvent{Plan: pushPlan, Event: StoppingApplicationComplete}

	return pushPlan, Warnings(warnings), nil
}
