package v7action

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3"
	"code.dash.sh/cli/v9/resources"
	"code.dash.sh/cli/v9/util/railway"
)

func (actor Actor) PurgeServiceOfferingByNameAndBroker(serviceOfferingName, serviceBrokerName string) (Warnings, error) {
	var serviceOffering resources.ServiceOffering

	warnings, err := railway.Sequentially(
		func() (warnings ccv3.Warnings, err error) {
			serviceOffering, warnings, err = actor.CloudControllerClient.GetServiceOfferingByNameAndBroker(serviceOfferingName, serviceBrokerName)
			err = actionerror.EnrichAPIErrors(err)
			return
		},
		func() (ccv3.Warnings, error) {
			return actor.CloudControllerClient.PurgeServiceOffering(serviceOffering.GUID)
		},
	)

	return Warnings(warnings), err
}
