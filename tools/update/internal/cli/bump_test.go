package cli

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/unmango/kubepkgs/tools/update/internal/schema"
)

var _ = Describe("describeBump", func() {
	file := func(k34, k35, sig34, sig35 string) *schema.File {
		return &schema.File{
			Supported: []string{"1.34", "1.35"},
			Kubernetes: map[string]schema.CoreEntry{
				"1.34": {Version: k34},
				"1.35": {Version: k35},
			},
			Sigs: []schema.Sig{{Name: "kind", Minors: map[string]string{"1.34": sig34, "1.35": sig35}}},
			Deps: []schema.Sig{{Name: "etcd", Minors: map[string]string{"1.34": "3.6.1", "1.35": "3.6.1"}}},
		}
	}

	It("describes nothing when the package is current", func() {
		title, checks := describeBump(file("1.34.1", "1.35.1", "0.1.0", "0.1.0"), file("1.34.1", "1.35.1", "0.1.0", "0.1.0"), "kind")
		Expect(title).To(BeEmpty())
		Expect(checks).To(BeEmpty())
	})

	It("names each Kubernetes patch bump and the core checks of its minor", func() {
		title, checks := describeBump(file("1.34.1", "1.35.1", "", ""), file("1.34.1", "1.35.2", "", ""), kubernetesTarget)
		Expect(title).To(Equal("kubernetes: 1.35.1 -> 1.35.2"))
		Expect(checks).To(Equal([]string{"core-1.35"}))
	})

	It("names a version shared by several minors once", func() {
		title, checks := describeBump(file("", "", "0.1.0", "0.1.0"), file("", "", "0.1.1", "0.1.1"), "kind")
		Expect(title).To(Equal("kind: 0.1.0 -> 0.1.1"))
		Expect(checks).To(Equal([]string{"sig-kind-0.1.1"}))
	})

	It("names a dep's checks by its roster", func() {
		after := file("", "", "", "")
		after.Deps[0].Minors["1.35"] = "3.6.2"
		title, checks := describeBump(file("", "", "", ""), after, "etcd")
		Expect(title).To(Equal("etcd: 3.6.1 -> 3.6.2"))
		Expect(checks).To(Equal([]string{"dep-etcd-3.6.2"}))
	})

	It("names a new minor and the one it retires", func() {
		after := file("", "1.35.1", "", "")
		after.Supported = []string{"1.35", "1.36"}
		after.Kubernetes["1.36"] = schema.CoreEntry{Version: "1.36.0"}
		delete(after.Kubernetes, "1.34")
		title, checks := describeBump(file("1.34.1", "1.35.1", "", ""), after, minorTarget)
		Expect(title).To(Equal("kubernetes: track 1.36.0, retire 1.34"))
		Expect(checks).To(Equal([]string{"core-1.36", "consistency"}))
	})
})

var _ = Describe("selectChecks", func() {
	It("matches a whole name or a prefix up to a dash", func() {
		names := []string{"core-1.35-kubectl", "core-1.35", "core-1.350-kubectl", "dep-etcd-3.6.2", "dep-etcdctl-3.6.2"}
		Expect(selectChecks(names, []string{"core-1.35", "dep-etcd-3.6.2"})).
			To(Equal([]string{"core-1.35-kubectl", "core-1.35", "dep-etcd-3.6.2"}))
	})
})
