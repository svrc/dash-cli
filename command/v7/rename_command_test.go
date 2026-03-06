package v7_test

import (
	"errors"

	"code.dash.sh/cli/v9/actor/v7action"
	"code.dash.sh/cli/v9/command/commandfakes"
	. "code.dash.sh/cli/v9/command/v7"
	"code.dash.sh/cli/v9/command/v7/v7fakes"
	"code.dash.sh/cli/v9/resources"
	"code.dash.sh/cli/v9/util/configv3"
	"code.dash.sh/cli/v9/util/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("rename Command", func() {
	var (
		input           *Buffer
		testUI          *ui.UI
		fakeConfig      *commandfakes.FakeConfig
		fakeSharedActor *commandfakes.FakeSharedActor
		fakeActor       *v7fakes.FakeActor
		cmd             RenameCommand
		executeErr      error
	)

	BeforeEach(func() {
		input = NewBuffer()
		testUI = ui.NewTestUI(input, NewBuffer(), NewBuffer())
		fakeConfig = new(commandfakes.FakeConfig)
		fakeSharedActor = new(commandfakes.FakeSharedActor)
		fakeActor = new(v7fakes.FakeActor)

		cmd = RenameCommand{
			BaseCommand: BaseCommand{
				UI:          testUI,
				Config:      fakeConfig,
				SharedActor: fakeSharedActor,
				Actor:       fakeActor,
			},
		}

		cmd.RequiredArgs.OldAppName = "old-agent-name"
		cmd.RequiredArgs.NewAppName = "new-agent-name"

		fakeActor.GetCurrentUserReturns(configv3.User{Name: "username"}, nil)
		fakeConfig.TargetedOrganizationReturns(configv3.Organization{Name: "targeted-org"})
		fakeConfig.TargetedSpaceReturns(configv3.Space{Name: "targeted-space"})
		fakeActor.RenameApplicationByNameAndSpaceGUIDReturns(resources.Agent{Name: "new-agent-name"}, v7action.Warnings{"rename-agent-warning"}, nil)
	})

	JustBeforeEach(func() {
		executeErr = cmd.Execute(nil)
	})

	When("checking target succeeds", func() {

		It("renames the agent", func() {
			Expect(testUI.Out).To(Say("Renaming agent old-agent-name to new-agent-name in org targeted-org / space targeted-space as username..."))
			Expect(testUI.Err).To(Say("rename-agent-warning"))
			Expect(testUI.Out).To(Say("OK"))
		})
	})

	When("agent and space are not targeted", func() {
		var (
			returnedError error
		)
		BeforeEach(func() {
			returnedError = errors.New("no org found")
			fakeSharedActor.CheckTargetReturns(returnedError)
		})
		It("fails", func() {
			targetOrg, targetSpace := fakeSharedActor.CheckTargetArgsForCall(0)
			Expect(targetOrg).To(BeTrue())
			Expect(targetSpace).To(BeTrue())
			Expect(executeErr).To(MatchError(returnedError))
		})
	})

	When("there is no CurrentUser", func() {
		var (
			returnedError error
		)
		BeforeEach(func() {
			returnedError = errors.New("current user not found")
			fakeActor.GetCurrentUserReturns(configv3.User{}, returnedError)
		})
		It("returns the CurrentUser error", func() {
			Expect(executeErr).To(MatchError(returnedError))
		})
	})

	When("the actor returns an error", func() {
		var (
			returnedError error
		)
		BeforeEach(func() {
			returnedError = errors.New("agent rename failed!")
			fakeActor.RenameApplicationByNameAndSpaceGUIDReturns(resources.Agent{Name: "new-agent-name"}, v7action.Warnings{"rename-agent-warning"}, returnedError)
		})

		It("returns the error", func() {
			Expect(testUI.Out).To(Say("Renaming agent old-agent-name to new-agent-name in org targeted-org / space targeted-space as username..."))
			Expect(testUI.Err).To(Say("rename-agent-warning"))
			Expect(executeErr).To(MatchError(returnedError))
		})
	})
})
