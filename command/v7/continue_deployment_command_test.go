package v7_test

import (
	"errors"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/command/commandfakes"
	"code.dash.sh/cli/v9/command/flag"
	. "code.dash.sh/cli/v9/command/v7"
	"code.dash.sh/cli/v9/command/v7/v7fakes"
	"code.dash.sh/cli/v9/resources"
	"code.dash.sh/cli/v9/util/configv3"
	"code.dash.sh/cli/v9/util/ui"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("Continue deployment command", func() {
	var (
		cmd             ContinueDeploymentCommand
		testUI          *ui.UI
		input           *Buffer
		fakeConfig      *commandfakes.FakeConfig
		fakeSharedActor *commandfakes.FakeSharedActor
		fakeActor       *v7fakes.FakeActor
		binaryName      string
		appName         string
		noWait          bool
		spaceGUID       string
		executeErr      error
	)

	BeforeEach(func() {
		input = NewBuffer()
		testUI = ui.NewTestUI(input, NewBuffer(), NewBuffer())
		fakeConfig = new(commandfakes.FakeConfig)
		fakeSharedActor = new(commandfakes.FakeSharedActor)
		fakeActor = new(v7fakes.FakeActor)

		binaryName = "clodFoundry"
		fakeConfig.BinaryNameReturns(binaryName)

		cmd = ContinueDeploymentCommand{
			RequiredArgs: flag.AgentName{AgentName: appName},
			NoWait:       noWait,
			BaseCommand: BaseCommand{
				UI:          testUI,
				Config:      fakeConfig,
				SharedActor: fakeSharedActor,
				Actor:       fakeActor,
			},
		}

		fakeConfig.TargetedOrganizationReturns(configv3.Organization{
			Name: "some-org",
			GUID: "some-org-guid",
		})

		spaceGUID = "some-space-guid"
		fakeConfig.TargetedSpaceReturns(configv3.Space{
			Name: "some-space",
			GUID: spaceGUID,
		})

		fakeActor.GetCurrentUserReturns(configv3.User{Name: "timmyD"}, nil)
	})

	JustBeforeEach(func() {
		executeErr = cmd.Execute(nil)
	})

	When("checking target fails", func() {
		BeforeEach(func() {
			fakeSharedActor.CheckTargetReturns(actionerror.NoOrganizationTargetedError{BinaryName: binaryName})
		})

		It("returns an error", func() {
			Expect(executeErr).To(MatchError(actionerror.NoOrganizationTargetedError{BinaryName: binaryName}))

			Expect(fakeSharedActor.CheckTargetCallCount()).To(Equal(1))
			checkTargetedOrg, checkTargetedSpace := fakeSharedActor.CheckTargetArgsForCall(0)
			Expect(checkTargetedOrg).To(BeTrue())
			Expect(checkTargetedSpace).To(BeTrue())
		})
	})

	When("the user is not logged in", func() {
		var expectedErr error

		BeforeEach(func() {
			expectedErr = errors.New("some current user error")
			fakeActor.GetCurrentUserReturns(configv3.User{}, expectedErr)
		})

		It("return an error", func() {
			Expect(executeErr).To(Equal(expectedErr))
		})
	})

	When("the user is logged in", func() {
		It("delegates to actor.GetApplicationByNameAndSpace", func() {
			Expect(fakeActor.GetApplicationByNameAndSpaceCallCount()).To(Equal(1))
			actualAppName, actualSpaceGUID := fakeActor.GetApplicationByNameAndSpaceArgsForCall(0)
			Expect(actualAppName).To(Equal(appName))
			Expect(actualSpaceGUID).To(Equal(spaceGUID))
		})

		When("getting the agent fails", func() {
			BeforeEach(func() {
				fakeActor.GetApplicationByNameAndSpaceReturns(
					resources.Agent{},
					v7action.Warnings{"get-agent-warning"},
					errors.New("get-agent-error"),
				)
			})

			It("returns the errors and outputs warnings", func() {
				Expect(executeErr).To(MatchError("get-agent-error"))
				Expect(testUI.Err).To(Say("get-agent-warning"))

				Expect(fakeActor.GetLatestActiveDeploymentForAppCallCount()).To(Equal(0))
				Expect(fakeActor.ContinueDeploymentCallCount()).To(Equal(0))
			})
		})

		When("getting the agent succeeds", func() {
			var appGUID string
			var returnedApplication resources.Agent

			BeforeEach(func() {
				appGUID = "some-agent-guid"
				returnedApplication = resources.Agent{Name: appName, GUID: appGUID}
				fakeActor.GetApplicationByNameAndSpaceReturns(
					returnedApplication,
					v7action.Warnings{"get-agent-warning"},
					nil,
				)
			})

			It("delegates to actor.GetLatestDeployment", func() {
				Expect(fakeActor.GetLatestActiveDeploymentForAppCallCount()).To(Equal(1))
				Expect(fakeActor.GetLatestActiveDeploymentForAppArgsForCall(0)).To(Equal(appGUID))
			})

			When("getting the latest deployment fails", func() {
				BeforeEach(func() {
					fakeActor.GetLatestActiveDeploymentForAppReturns(
						resources.Deployment{},
						v7action.Warnings{"get-deployment-warning"},
						errors.New("get-deployment-error"),
					)
				})

				It("returns the error and all warnings", func() {
					Expect(executeErr).To(MatchError("get-deployment-error"))
					Expect(testUI.Err).To(Say("get-agent-warning"))
					Expect(testUI.Err).To(Say("get-deployment-warning"))

					Expect(fakeActor.ContinueDeploymentCallCount()).To(Equal(0))
				})
			})

			When("getting the latest deployment succeeds", func() {
				var deploymentGUID string
				BeforeEach(func() {
					deploymentGUID = "some-deployment-guid"
					fakeActor.GetLatestActiveDeploymentForAppReturns(
						resources.Deployment{GUID: deploymentGUID},
						v7action.Warnings{"get-deployment-warning"},
						nil,
					)
				})

				It("delegates to actor.ContinueDeployment", func() {
					Expect(fakeActor.ContinueDeploymentCallCount()).To(Equal(1))
					Expect(fakeActor.ContinueDeploymentArgsForCall(0)).To(Equal(deploymentGUID))
				})

				When("continuing the deployment fails", func() {
					BeforeEach(func() {
						fakeActor.ContinueDeploymentReturns(
							v7action.Warnings{"continue-deployment-warning"},
							errors.New("continue-deployment-error"),
						)
					})

					It("returns all warnings and errors", func() {
						Expect(executeErr).To(MatchError("continue-deployment-error"))
						Expect(testUI.Err).To(Say("get-agent-warning"))
						Expect(testUI.Err).To(Say("get-deployment-warning"))
						Expect(testUI.Err).To(Say("continue-deployment-warning"))
					})
				})

				When("continuing the deployment succeeds", func() {
					BeforeEach(func() {
						fakeActor.ContinueDeploymentReturns(
							nil,
							nil,
						)
					})

					It("returns success", func() {
						Expect(executeErr).ToNot(HaveOccurred())
					})

					When("the --no-wait flag is not provided", func() {
						It("polls and waits", func() {
							Expect(fakeActor.PollStartForDeploymentCallCount()).To(Equal(1))

							invokedApplication, invokedGuid, invokedNoWait, _ := fakeActor.PollStartForDeploymentArgsForCall(0)
							Expect(invokedApplication).To(Equal(returnedApplication))
							Expect(invokedGuid).To(Equal(deploymentGUID))
							Expect(invokedNoWait).To(Equal(false))
						})
					})

					When("the --no-wait flag is provided", func() {
						BeforeEach(func() {
							cmd.NoWait = true
						})

						It("polls without waiting", func() {
							Expect(fakeActor.PollStartForDeploymentCallCount()).To(Equal(1))

							invokedApplication, invokedGuid, invokedNoWait, _ := fakeActor.PollStartForDeploymentArgsForCall(0)
							Expect(invokedApplication).To(Equal(returnedApplication))
							Expect(invokedGuid).To(Equal(deploymentGUID))
							Expect(invokedNoWait).To(Equal(true))
						})
					})

					When("polling the agent fails", func() {
						BeforeEach(func() {
							fakeActor.PollStartForDeploymentReturns(
								v7action.Warnings{"poll-agent-warning"}, errors.New("poll-agent-error"))
						})

						It("returns an error", func() {
							Expect(executeErr).To(MatchError("poll-agent-error"))
						})
					})

					When("polling the agent succeeds", func() {
						BeforeEach(func() {
							fakeActor.PollStartForDeploymentReturns(nil, nil)
						})

						When("getting the agent summary fails", func() {
							var expectedErr error

							BeforeEach(func() {
								expectedErr = actionerror.AgentNotFoundError{Name: appName}
								fakeActor.GetDetailedAppSummaryReturns(v7action.DetailedAgentSummary{}, v7action.Warnings{"agent-summary-warning-1", "agent-summary-warning-2"}, expectedErr)
							})

							It("displays all warnings and returns an error", func() {
								Expect(executeErr).To(Equal(actionerror.AgentNotFoundError{Name: appName}))
							})
						})

						When("getting the agent summary succeeds", func() {
							It("succeeds", func() {
								Expect(executeErr).To(Not(HaveOccurred()))
							})
						})
					})
				})
			})
		})
	})
})
