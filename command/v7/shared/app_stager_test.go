package shared_test

import (
	"context"
	"errors"
	"time"

	"code.dash.sh/cli/v9/actor/actionerror"
	"code.dash.sh/cli/v9/actor/sharedaction"
	"code.dash.sh/cli/v9/actor/sharedaction/sharedactionfakes"
	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/api/cloudcontroller/ccv3/constant"
	"code.dash.sh/cli/v9/command/commandfakes"
	"code.dash.sh/cli/v9/command/v7/shared"
	"code.dash.sh/cli/v9/command/v7/v7fakes"
	"code.dash.sh/cli/v9/resources"
	"code.dash.sh/cli/v9/util/configv3"
	"code.dash.sh/cli/v9/util/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("agent stager", func() {
	var (
		appStager          shared.AgentStager
		executeErr         error
		testUI             *ui.UI
		fakeConfig         *commandfakes.FakeConfig
		fakeActor          *v7fakes.FakeActor
		fakeLogCacheClient *sharedactionfakes.FakeLogCacheClient

		app               resources.Agent
		space             configv3.Space
		organization      configv3.Organization
		pkgGUID           string
		strategy          constant.DeploymentStrategy
		maxInFlight       int
		noWait            bool
		appAction         constant.ApplicationAction
		canaryWeightSteps []resources.CanaryStep

		allLogsWritten   chan bool
		closedTheStreams bool
	)

	const dropletCreateTime = "2017-08-14T21:16:42Z"

	Context("StageAndStart", func() {
		BeforeEach(func() {
			testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
			fakeConfig = new(commandfakes.FakeConfig)
			fakeConfig.BinaryNameReturns("some-binary-name")
			fakeActor = new(v7fakes.FakeActor)
			fakeLogCacheClient = new(sharedactionfakes.FakeLogCacheClient)
			allLogsWritten = make(chan bool)

			pkgGUID = "package-guid"
			app = resources.Agent{GUID: "agent-guid", Name: "agent-name"}
			space = configv3.Space{Name: "some-space", GUID: "some-space-guid"}
			organization = configv3.Organization{Name: "some-org"}
			strategy = constant.DeploymentStrategyDefault
			maxInFlight = 2
			appAction = constant.ApplicationRestarting

			fakeActor.GetStreamingLogsForApplicationByNameAndSpaceStub = func(appName string, spaceGUID string, client sharedaction.LogCacheClient) (<-chan sharedaction.LogMessage, <-chan error, context.CancelFunc, v7action.Warnings, error) {
				logStream := make(chan sharedaction.LogMessage)
				errorStream := make(chan error)
				closedTheStreams = false

				cancelFunc := func() {
					if closedTheStreams {
						return
					}
					closedTheStreams = true
					close(logStream)
					close(errorStream)
				}
				go func() {
					logStream <- *sharedaction.NewLogMessage("Here's an output log!", "OUT", time.Now(), "OUT", "sourceInstance-1")
					logStream <- *sharedaction.NewLogMessage("Here's a staging log!", sharedaction.StagingLog, time.Now(), sharedaction.StagingLog, "sourceInstance-2")
					errorStream <- errors.New("something bad happened while trying to get staging logs")
					allLogsWritten <- true
				}()

				return logStream, errorStream, cancelFunc, v7action.Warnings{"get-logs-warning"}, nil
			}
			fakeActor.StagePackageStub = func(packageGUID, appName, spaceGUID string) (<-chan resources.Droplet, <-chan v7action.Warnings, <-chan error) {
				dropletStream := make(chan resources.Droplet)
				warningsStream := make(chan v7action.Warnings)
				errorStream := make(chan error)

				go func() {
					<-allLogsWritten
					defer close(dropletStream)
					defer close(warningsStream)
					defer close(errorStream)
					warningsStream <- v7action.Warnings{"stage-package-warning"}
					dropletStream <- resources.Droplet{
						GUID:      "some-droplet-guid",
						CreatedAt: dropletCreateTime,
						State:     constant.DropletStaged,
					}
				}()

				return dropletStream, warningsStream, errorStream
			}
		})

		JustBeforeEach(func() {
			appStager = shared.NewAppStager(fakeActor, testUI, fakeConfig, fakeLogCacheClient)
			opts := shared.AgentStartOpts{
				AppAction:   appAction,
				MaxInFlight: maxInFlight,
				NoWait:      noWait,
				Strategy:    strategy,
				CanarySteps: canaryWeightSteps,
			}
			executeErr = appStager.StageAndStart(app, space, organization, pkgGUID, opts)
		})

		It("stages and starts the agent", func() {
			Expect(executeErr).ToNot(HaveOccurred())
			Expect(testUI.Out).To(Say("Staging agent and tracing logs..."))

			user, err := fakeActor.GetCurrentUser()
			Expect(err).NotTo(HaveOccurred())
			Expect(testUI.Out).To(Say(`Restarting agent %s in org %s / space %s as %s\.\.\.`, app.Name, organization.Name, space.Name, user.Name))
			Expect(testUI.Out).To(Say("Waiting for agent to start..."))

		})

		When("staging fails", func() {
			JustAfterEach(func() {
				Expect(closedTheStreams).To(BeTrue())
			})
			BeforeEach(func() {
				expectedErr := errors.New("package-staging-error")
				fakeActor.StagePackageStub = func(packageGUID, _, _ string) (<-chan resources.Droplet, <-chan v7action.Warnings, <-chan error) {

					dropletStream := make(chan resources.Droplet)
					warningsStream := make(chan v7action.Warnings)
					errorStream := make(chan error)

					go func() {
						<-allLogsWritten
						defer close(dropletStream)
						defer close(warningsStream)
						defer close(errorStream)
						warningsStream <- v7action.Warnings{"some-package-warning", "some-other-package-warning"}
						errorStream <- expectedErr
					}()

					return dropletStream, warningsStream, errorStream
				}
			})

			It("displays all warnings and returns an error", func() {
				Expect(executeErr).To(MatchError("package-staging-error"))

				Expect(testUI.Err).To(Say("some-package-warning"))
				Expect(testUI.Err).To(Say("some-other-package-warning"))
			})
		})

		When("starting fails", func() {
			BeforeEach(func() {
				fakeActor.StartApplicationReturns(
					v7action.Warnings{"start-agent-warning"}, errors.New("start-agent-error"))
			})

			It("returns an error", func() {
				Expect(executeErr).To(MatchError("start-agent-error"))
			})
		})

		When("The deployment strategy is rolling with nowait", func() {
			BeforeEach(func() {
				strategy = constant.DeploymentStrategyRolling
				noWait = true
				maxInFlight = 5
				appStager = shared.NewAppStager(fakeActor, testUI, fakeConfig, fakeLogCacheClient)
			})

			It("Restages and starts the agent", func() {
				Expect(executeErr).NotTo(HaveOccurred())

				Expect(testUI.Out).To(Say("Creating deployment for agent %s...", app.Name))
				Expect(testUI.Out).To(Say("Waiting for agent to deploy..."))

				Expect(testUI.Out).To(Say("First instance restaged correctly, restaging remaining in the background"))
			})

			It("creates expected deployment", func() {
				Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1), "CreateDeployment...")
				dep := fakeActor.CreateDeploymentArgsForCall(0)
				Expect(dep.Options.MaxInFlight).To(Equal(5))
				Expect(string(dep.Strategy)).To(Equal("rolling"))
			})
		})

		When("deployment strategy is canary", func() {
			BeforeEach(func() {
				strategy = constant.DeploymentStrategyCanary
				noWait = true
				maxInFlight = 5
				canaryWeightSteps = []resources.CanaryStep{{InstanceWeight: 1}, {InstanceWeight: 2}, {InstanceWeight: 3}}
				appStager = shared.NewAppStager(fakeActor, testUI, fakeConfig, fakeLogCacheClient)
			})

			It("creates expected deployment", func() {
				Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1), "CreateDeployment...")
				dep := fakeActor.CreateDeploymentArgsForCall(0)
				Expect(dep.Options.MaxInFlight).To(Equal(5))
				Expect(string(dep.Strategy)).To(Equal("canary"))
				Expect(dep.Options.CanaryDeploymentOptions.Steps).To(Equal([]resources.CanaryStep{{InstanceWeight: 1}, {InstanceWeight: 2}, {InstanceWeight: 3}}))
			})
		})
	})

	Context("StageApp", func() {
		var (
			droplet resources.Droplet
		)

		BeforeEach(func() {
			testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
			fakeConfig = new(commandfakes.FakeConfig)
			fakeConfig.BinaryNameReturns("some-binary-name")
			fakeActor = new(v7fakes.FakeActor)
			fakeLogCacheClient = new(sharedactionfakes.FakeLogCacheClient)
			allLogsWritten = make(chan bool)

			pkgGUID = "package-guid"
			app = resources.Agent{GUID: "agent-guid", Name: "agent-name"}
			space = configv3.Space{Name: "some-space", GUID: "some-space-guid"}
			organization = configv3.Organization{Name: "some-org"}
			strategy = constant.DeploymentStrategyDefault

			fakeActor.GetStreamingLogsForApplicationByNameAndSpaceStub = func(appName string, spaceGUID string, client sharedaction.LogCacheClient) (<-chan sharedaction.LogMessage, <-chan error, context.CancelFunc, v7action.Warnings, error) {
				logStream := make(chan sharedaction.LogMessage)
				errorStream := make(chan error)
				closedTheStreams = false

				cancelFunc := func() {
					if closedTheStreams {
						return
					}
					closedTheStreams = true
					close(logStream)
					close(errorStream)
				}
				go func() {
					logStream <- *sharedaction.NewLogMessage("Here's an output log!", "OUT", time.Now(), "OUT", "sourceInstance-1")
					logStream <- *sharedaction.NewLogMessage("Here's a staging log!", sharedaction.StagingLog, time.Now(), sharedaction.StagingLog, "sourceInstance-2")
					errorStream <- errors.New("something bad happened while trying to get staging logs")
					allLogsWritten <- true
				}()

				return logStream, errorStream, cancelFunc, v7action.Warnings{"get-logs-warning"}, nil
			}
			fakeActor.StagePackageStub = func(packageGUID, appName, spaceGUID string) (<-chan resources.Droplet, <-chan v7action.Warnings, <-chan error) {
				dropletStream := make(chan resources.Droplet)
				warningsStream := make(chan v7action.Warnings)
				errorStream := make(chan error)

				go func() {
					<-allLogsWritten
					defer close(dropletStream)
					defer close(warningsStream)
					defer close(errorStream)
					warningsStream <- v7action.Warnings{"stage-package-warning"}
					dropletStream <- resources.Droplet{
						GUID:      "some-droplet-guid",
						CreatedAt: dropletCreateTime,
						State:     constant.DropletStaged,
					}
				}()

				return dropletStream, warningsStream, errorStream
			}
		})

		JustBeforeEach(func() {
			appStager = shared.NewAppStager(fakeActor, testUI, fakeConfig, fakeLogCacheClient)
			droplet, executeErr = appStager.StageApp(
				app,
				pkgGUID,
				space,
			)
		})

		It("stages the agent and polls until it is complete", func() {
			Expect(testUI.Out).To(Say("Staging agent and tracing logs..."))
			Expect(executeErr).ToNot(HaveOccurred())
			Expect(droplet).To(Equal(
				resources.Droplet{
					GUID:      "some-droplet-guid",
					CreatedAt: dropletCreateTime,
					State:     constant.DropletStaged,
				},
			))
			Expect(fakeActor.StagePackageCallCount()).To(Equal(1))
			inputPackageGUID, inputAppName, inputSpaceGUID := fakeActor.StagePackageArgsForCall(0)
			Expect(inputPackageGUID).To(Equal("package-guid"))
			Expect(inputAppName).To(Equal("agent-name"))
			Expect(inputSpaceGUID).To(Equal("some-space-guid"))
		})

		When("getting logs for the agent fails because getting the agent fails", func() {
			BeforeEach(func() {
				fakeActor.GetStreamingLogsForApplicationByNameAndSpaceReturns(
					nil, nil, nil, v7action.Warnings{"get-log-streaming-warning"}, errors.New("get-log-streaming-error"))
			})

			It("displays all warnings and returns an error", func() {
				Expect(executeErr).To(MatchError("get-log-streaming-error"))
				Expect(droplet).To(Equal(resources.Droplet{}))
				Expect(testUI.Err).To(Say("get-log-streaming-warning"))
			})
		})

		When("staging the package fails", func() {
			JustAfterEach(func() {
				Expect(closedTheStreams).To(BeTrue())
			})
			BeforeEach(func() {
				expectedErr := errors.New("package-staging-error")
				fakeActor.StagePackageStub = func(packageGUID, _, _ string) (<-chan resources.Droplet, <-chan v7action.Warnings, <-chan error) {

					dropletStream := make(chan resources.Droplet)
					warningsStream := make(chan v7action.Warnings)
					errorStream := make(chan error)

					go func() {
						<-allLogsWritten
						defer close(dropletStream)
						defer close(warningsStream)
						defer close(errorStream)
						warningsStream <- v7action.Warnings{"some-package-warning", "some-other-package-warning"}
						errorStream <- expectedErr
					}()

					return dropletStream, warningsStream, errorStream
				}
			})

			It("displays all warnings and returns an error", func() {
				Expect(executeErr).To(MatchError("package-staging-error"))

				Expect(testUI.Err).To(Say("some-package-warning"))
				Expect(testUI.Err).To(Say("some-other-package-warning"))
			})
		})
	})

	Context("StartApp", func() {
		var (
			resourceGUID string
		)

		BeforeEach(func() {
			testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
			fakeConfig = new(commandfakes.FakeConfig)
			fakeConfig.BinaryNameReturns("some-binary-name")
			fakeActor = new(v7fakes.FakeActor)
			fakeLogCacheClient = new(sharedactionfakes.FakeLogCacheClient)
			allLogsWritten = make(chan bool)

			strategy = constant.DeploymentStrategyDefault
			noWait = true
			maxInFlight = 2
			appAction = constant.ApplicationRestarting
			canaryWeightSteps = nil

			app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStarted}
			space = configv3.Space{Name: "some-space", GUID: "some-space-guid"}
			organization = configv3.Organization{Name: "some-org"}
			resourceGUID = "droplet-guid"

			fakeActor.GetCurrentUserReturns(configv3.User{Name: "steve"}, nil)
			fakeActor.GetDetailedAppSummaryReturns(v7action.DetailedAgentSummary{}, v7action.Warnings{"agent-summary-warning-1", "agent-summary-warning-2"}, nil)
		})

		JustBeforeEach(func() {
			appStager = shared.NewAppStager(fakeActor, testUI, fakeConfig, fakeLogCacheClient)
			opts := shared.AgentStartOpts{
				Strategy:    strategy,
				NoWait:      noWait,
				MaxInFlight: maxInFlight,
				AppAction:   appAction,
				CanarySteps: canaryWeightSteps,
			}
			executeErr = appStager.StartApp(app, space, organization, resourceGUID, opts)
		})

		When("the deployment strategy is rolling", func() {
			BeforeEach(func() {
				strategy = constant.DeploymentStrategyRolling
				fakeActor.CreateDeploymentReturns(
					"some-deployment-guid",
					v7action.Warnings{"create-deployment-warning"},
					nil,
				)

				fakeActor.PollStartForDeploymentReturns(
					v7action.Warnings{"poll-start-warning"},
					nil,
				)
			})

			When("the appAction is rolling back", func() {
				BeforeEach(func() {
					appAction = constant.ApplicationRollingBack
					resourceGUID = "revision-guid"
					fakeActor.CreateDeploymentReturns(
						"some-deployment-guid",
						v7action.Warnings{"create-deployment-warning"},
						nil,
					)
				})

				It("displays output for each step of rolling back", func() {
					Expect(executeErr).NotTo(HaveOccurred())

					Expect(testUI.Out).To(Say("Creating deployment for agent %s...", app.Name))
					Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1), "CreateDeployment...")
					dep := fakeActor.CreateDeploymentArgsForCall(0)
					Expect(dep.Relationships[constant.RelationshipTypeApplication].GUID).To(Equal(app.GUID))
					Expect(dep.RevisionGUID).To(Equal("revision-guid"))
					Expect(dep.Options.MaxInFlight).To(Equal(2))
					Expect(testUI.Err).To(Say("create-deployment-warning"))

					Expect(testUI.Out).To(Say("Waiting for agent to deploy..."))
					Expect(fakeActor.PollStartForDeploymentCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("poll-start-warning"))
				})
			})

			When("the agent starts successfully", func() {
				BeforeEach(func() {
					maxInFlight = 3
				})

				It("displays output for each step of deploying", func() {
					Expect(executeErr).To(BeNil())

					Expect(testUI.Out).To(Say("Creating deployment for agent %s...", app.Name))
					Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1))
					dep := fakeActor.CreateDeploymentArgsForCall(0)
					Expect(dep.Relationships[constant.RelationshipTypeApplication].GUID).To(Equal(app.GUID))
					Expect(dep.DropletGUID).To(Equal("droplet-guid"))
					Expect(dep.Options.MaxInFlight).To(Equal(3))
					Expect(testUI.Err).To(Say("create-deployment-warning"))

					Expect(testUI.Out).To(Say("Waiting for agent to deploy..."))
					Expect(fakeActor.PollStartForDeploymentCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("poll-start-warning"))
				})
			})

			When("creating a deployment fails", func() {
				BeforeEach(func() {
					fakeActor.CreateDeploymentReturns(
						"",
						v7action.Warnings{"create-deployment-warning"},
						errors.New("create-deployment-error"),
					)
				})

				It("returns an error", func() {
					Expect(executeErr).To(MatchError("create-deployment-error"))
				})
			})

			When("polling fails for a rolling restage", func() {
				BeforeEach(func() {
					fakeActor.PollStartForDeploymentReturns(
						v7action.Warnings{"poll-start-warning"},
						errors.New("poll-start-error"),
					)
				})

				It("returns an error", func() {
					Expect(executeErr).To(MatchError("poll-start-error"))
				})
			})
		})

		When("the deployment strategy is NOT rolling", func() {
			BeforeEach(func() {
				fakeActor.StopApplicationReturns(
					v7action.Warnings{"stop-agent-warning"}, nil)
				fakeActor.SetApplicationDropletReturns(
					v7action.Warnings{"set-droplet-warning"}, nil)
				fakeActor.StartApplicationReturns(
					v7action.Warnings{"start-agent-warning"}, nil)
				fakeActor.PollStartReturns(
					v7action.Warnings{"poll-agent-warning"}, nil)

			})

			When("the agent action is starting", func() {
				BeforeEach(func() {
					appAction = constant.ApplicationStarting
					app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStopped}
				})

				It("displays output for each step of starting", func() {
					Expect(executeErr).To(BeNil())

					user, err := fakeActor.GetCurrentUser()
					Expect(err).NotTo(HaveOccurred())
					Expect(testUI.Out).To(Say(`Starting agent %s in org %s / space %s as %s\.\.\.`, app.Name, organization.Name, space.Name, user.Name))

					Expect(testUI.Out).NotTo(Say("Stopping agent..."))
					Expect(fakeActor.StopApplicationCallCount()).To(Equal(0))

					Expect(fakeActor.SetApplicationDropletCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("set-droplet-warning"))

					Expect(testUI.Out).To(Say("Waiting for agent to start..."))
					Expect(fakeActor.StartApplicationCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("start-agent-warning"))

					Expect(fakeActor.PollStartCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("poll-agent-warning"))
				})

				When("the agent is already started", func() {
					BeforeEach(func() {
						app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStarted}
					})
					It("does not attempt to start the agent", func() {
						Expect(executeErr).To(BeNil())
						Expect(testUI.Out).To(Say(`Agent '%s' is already started.`, app.Name))
						Expect(fakeActor.StartApplicationCallCount()).To(Equal(0))
					})
				})
			})

			When("the agent action is rollback", func() {
				BeforeEach(func() {
					appAction = constant.ApplicationRollingBack
					strategy = constant.DeploymentStrategyCanary
					canaryWeightSteps = []resources.CanaryStep{{InstanceWeight: 1}, {InstanceWeight: 2}}
					app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStarted}
				})

				It("displays output for each step of starting", func() {
					Expect(executeErr).To(BeNil())

					Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1))
					deployment := fakeActor.CreateDeploymentArgsForCall(0)
					Expect(deployment.Strategy).To(Equal(constant.DeploymentStrategyCanary))
					Expect(deployment.Options.CanaryDeploymentOptions.Steps).To(Equal(canaryWeightSteps))
				})
			})

			When("the agent action is restarting", func() {
				It("displays output for each step of restarting", func() {
					Expect(executeErr).To(BeNil())

					user, err := fakeActor.GetCurrentUser()
					Expect(err).NotTo(HaveOccurred())
					Expect(testUI.Out).To(Say(`Restarting agent %s in org %s / space %s as %s\.\.\.`, app.Name, organization.Name, space.Name, user.Name))

					Expect(testUI.Out).To(Say("Stopping agent..."))
					Expect(fakeActor.StopApplicationCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("stop-agent-warning"))

					Expect(fakeActor.SetApplicationDropletCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("set-droplet-warning"))

					Expect(testUI.Out).To(Say("Waiting for agent to start..."))
					Expect(fakeActor.StartApplicationCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("start-agent-warning"))

					Expect(fakeActor.PollStartCallCount()).To(Equal(1))
					Expect(testUI.Err).To(Say("poll-agent-warning"))
				})

				When("the agent is already stopped", func() {
					BeforeEach(func() {
						app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStopped}
					})

					It("does not stop the agent", func() {
						Expect(executeErr).To(BeNil())
						Expect(testUI.Out).NotTo(Say("Stopping agent..."))
						Expect(fakeActor.StopApplicationCallCount()).To(Equal(0))
					})
				})

				When("stopping the agent fails", func() {
					BeforeEach(func() {
						fakeActor.StopApplicationReturns(
							v7action.Warnings{"stop-agent-warning"}, errors.New("stop-agent-error"))
					})

					It("returns an error", func() {
						Expect(executeErr).To(MatchError("stop-agent-error"))
					})
				})
			})

			When("deployment is canary and steps are provided", func() {
				BeforeEach(func() {
					appAction = constant.ApplicationStarting
					strategy = constant.DeploymentStrategyCanary
					canaryWeightSteps = []resources.CanaryStep{{InstanceWeight: 1}, {InstanceWeight: 2}, {InstanceWeight: 3}}
					app = resources.Agent{GUID: "agent-guid", Name: "agent-name", State: constant.ApplicationStopped}
				})

				It("displays output for each step of starting", func() {
					Expect(executeErr).To(BeNil())
					Expect(fakeActor.CreateDeploymentCallCount()).To(Equal(1), "CreateDeployment...")
					dep := fakeActor.CreateDeploymentArgsForCall(0)
					Expect(dep.Options.MaxInFlight).To(Equal(2))
					Expect(string(dep.Strategy)).To(Equal("canary"))
					Expect(dep.Options.CanaryDeploymentOptions.Steps).To(Equal([]resources.CanaryStep{{InstanceWeight: 1}, {InstanceWeight: 2}, {InstanceWeight: 3}}))
				})
			})

			When("a droplet guid is not provided", func() {
				BeforeEach(func() {
					resourceGUID = ""
				})

				It("does not try to set the agent droplet", func() {
					Expect(executeErr).To(BeNil())
					Expect(fakeActor.SetApplicationDropletCallCount()).To(Equal(0))
				})
			})

			When("setting the droplet fails", func() {
				BeforeEach(func() {
					fakeActor.SetApplicationDropletReturns(
						v7action.Warnings{"set-droplet-warning"}, errors.New("set-droplet-error"))
				})

				It("returns an error", func() {
					Expect(executeErr).To(MatchError("set-droplet-error"))
				})
			})

			When("starting the agent fails", func() {
				BeforeEach(func() {
					fakeActor.StartApplicationReturns(
						v7action.Warnings{"start-agent-warning"}, errors.New("start-agent-error"))
				})

				It("returns an error", func() {
					Expect(executeErr).To(MatchError("start-agent-error"))
				})
			})

			When("polling the agent fails", func() {
				BeforeEach(func() {
					fakeActor.PollStartReturns(
						v7action.Warnings{"poll-agent-warning"}, errors.New("poll-agent-error"))
				})

				It("returns an error", func() {
					Expect(executeErr).To(MatchError("poll-agent-error"))
				})
			})
		})

		It("Gets the detailed agent summary", func() {
			Expect(fakeActor.GetDetailedAppSummaryCallCount()).To(Equal(1))
			appName, targetedSpaceGUID, obfuscatedValues := fakeActor.GetDetailedAppSummaryArgsForCall(0)
			Expect(appName).To(Equal(app.Name))
			Expect(targetedSpaceGUID).To(Equal("some-space-guid"))
			Expect(obfuscatedValues).To(BeFalse())
		})

		It("displays the warnings", func() {
			Expect(testUI.Err).To(Say("agent-summary-warning-1"))
			Expect(testUI.Err).To(Say("agent-summary-warning-2"))

		})

		When("getting the agent summary fails", func() {
			var expectedErr error

			BeforeEach(func() {
				expectedErr = actionerror.AgentNotFoundError{Name: app.Name}
				fakeActor.GetDetailedAppSummaryReturns(v7action.DetailedAgentSummary{}, v7action.Warnings{"agent-summary-warning-1", "agent-summary-warning-2"}, expectedErr)
			})

			It("displays all warnings and returns an error", func() {
				Expect(executeErr).To(Equal(actionerror.AgentNotFoundError{Name: app.Name}))
			})
		})

		It("succeeds", func() {
			Expect(executeErr).To(Not(HaveOccurred()))
		})
	})
})
