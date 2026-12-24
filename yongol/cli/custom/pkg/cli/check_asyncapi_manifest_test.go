//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncAPIManifest — manifest에 check 진단이 있으면 app끼리의 경로 대조만 건너뛰고 문서 자체의 검사는 한다
package cli

import (
	"maps"
	"strings"
	"testing"
)

func TestCheckAsyncAPIManifest(t *testing.T) {
	const man, doc, other = "manifest.yaml", "relay/api/asyncapi.yaml", "other/api/asyncapi.yaml"
	specs := maps.Clone(asyncSpecs)
	specs[other] = specs[doc]
	specs[man] += "relay: {route_prefix: /a}\nother: {route_prefix: /b}\n"
	if got := codesText(checkAsyncAPI(writeTree(t, specs), true, checkOptions{})); got != "" {
		t.Errorf("clean: %s", got)
	}
	for _, port := range []string{"prot: 8443", "port: x", "port: 0"} {
		broken := editedSpecs(t, specs, []string{man, "port: 8443", port})
		if got := codesText(checkAsyncAPI(writeTree(t, broken), true, checkOptions{})); got != "" {
			t.Errorf("%s: %s", port, got)
		}
		broken[other] = strings.Replace(broken[other], "asyncapi: 3.1.0", "asyncapi: 3.0.0", 1)
		if got := codesText(checkAsyncAPI(writeTree(t, broken), true, checkOptions{})); got != "AAP-006" {
			t.Errorf("%s with a broken document: %s", port, got)
		}
	}
}
