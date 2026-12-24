//ff:func feature=ftoa type=test-helper control=sequence
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "# api/openapi.yaml" 주석에서 나눠 두 SSOT로 파싱하고 Check한다
package ftoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "# api/openapi.yaml"
// comment line into the features catalog and the OpenAPI document of one
// app (paths under specs/<app>/), parses both and runs Check.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	fsrc, asrc, ok := strings.Cut(src, "# api/openapi.yaml\n")
	if !ok {
		t.Fatalf("example has no \"# api/openapi.yaml\" line:\n%s", src)
	}
	return Check(parseFeatures(t, fsrc), map[string]*openapi.Document{"shop": parseAPI(t, asrc)})
}
