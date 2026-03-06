package configv3_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"code.dash.sh/cli/v9/util/configv3"
)

var _ = Describe("K8s", func() {
	var config configv3.Config

	BeforeEach(func() {
		config = configv3.Config{}
	})

	Describe("IsDASHOnK8s", func() {
		It("returns false by default", func() {
			Expect(config.IsDASHOnK8s()).To(BeFalse())
		})

		When("the config is pointed to cf-on-k8s", func() {
			BeforeEach(func() {
				config.ConfigFile.DASHOnK8s = configv3.DASHOnK8s{
					Enabled: true,
				}
			})

			It("returns true", func() {
				Expect(config.IsDASHOnK8s()).To(BeTrue())
			})
		})
	})
})
