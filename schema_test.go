package source

import (
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesASourceWithOneOriginAndNothingElse(t *testing.T) {
	sum := strings.Repeat("a", 64)
	plugintest.Schema(t, map[string]map[string]bool{
		"#Source": {
			`{"description":"d","oci":"quay.io/x","os":"arch"}`:                                              true,
			`{"description":"d","oci":"localhost:5000/a/b:1@sha256:` + sum + `"}`:                            true,
			`{"description":"d","disk":{"url":"https://x.org/a.qcow2"},"os":"arch"}`:                         true,
			`{"description":"d","disk":{"url":"https://x.org/a.qcow2","sha256":"` + sum + `"},"os":"arch"}`:  true,
			`{"description":"d","iso":{"url":"https://x.org/a.iso","config":{"any":[1]}},"os":"arch"}`:       true,
			`{"description":"d","bootstrap":{"builder":"arch.pacstrap","package":["base"]},"os":"arch"}`:     true,
			`{"description":"d","os":"arch"}`:                                                                false,
			`{"oci":"quay.io/x","os":"arch"}`:                                                                false,
			`{"description":"d","oci":"quay.io/x","disk":{"url":"https://x.org/a.qcow2"},"os":"arch"}`:       false,
			`{"description":"d","oci":"fedora","os":"arch"}`:                                                 false,
			`{"description":"d","oci":"https://quay.io/x","os":"arch"}`:                                      false,
			`{"description":"d","disk":{"url":"https://x.org/a.qcow2","config":{}},"os":"arch"}`:             false,
			`{"description":"d","disk":{"url":"https://x.org/a.qcow2","sha256":"short"},"os":"arch"}`:        false,
			`{"description":"d","bootstrap":{"package":["base"]},"os":"arch"}`:                               false,
			`{"description":"d","bootstrap":{"builder":"pacstrap","package":{"arch":["base"]}},"os":"arch"}`: false,
			`{"description":"d","oci":"quay.io/x","os":"arch","tag":"1"}`:                                    false,
		},
	})
}
