package actionerror_test

import (
	"code.dash.sh/cli/v9/actor/actionerror"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PackageNotFoundInAgentError", func() {
	Describe("Error", func() {
		When("package GUID and agent name are specified", func() {
			It("returns an error message with both", func() {
				err := actionerror.PackageNotFoundInAgentError{
					GUID:      "some-package-guid",
					AgentName: "zora",
				}
				Expect(err.Error()).To(
					Equal("Package with guid 'some-package-guid' not found in agent 'zora'."))
			})
		})
		When("the agent name is specified and package GUID is not", func() {
			It("returns an error message with the agent name that is missing packages", func() {
				err := actionerror.PackageNotFoundInAgentError{
					AgentName: "dora",
				}
				Expect(err.Error()).To(Equal("Package not found in agent 'dora'."))
			})
		})
		When("neither agent name nor package GUID is specified", func() {
			It("returns a generic error message for the missing package", func() {
				err := actionerror.PackageNotFoundInAgentError{}
				Expect(err.Error()).To(Equal("Package not found."))
			})
		})
	})
})
