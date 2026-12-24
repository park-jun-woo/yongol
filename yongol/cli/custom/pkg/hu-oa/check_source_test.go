//ff:func feature=huoa type=test-helper control=sequence
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "# api/openapi.yaml" 주석에서 나눠 두 SSOT로 파싱하고 Check한다
package huoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "# api/openapi.yaml"
// comment line into a .hurl file, named by its first comment line
// ("# tests/smoke.hurl"), and the OpenAPI document of one app (paths
// under specs/<app>/), parses both and runs Check.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	hsrc, asrc, ok := strings.Cut(src, "# api/openapi.yaml\n")
	head, _, _ := strings.Cut(hsrc, "\n")
	path, named := strings.CutPrefix(head, "# ")
	if !ok || !named {
		t.Fatalf("example has no \"# tests/<file>.hurl\" or \"# api/openapi.yaml\" line:\n%s", src)
	}
	return Check([]hurl.File{parseHurl(t, path, hsrc)}, map[string]*openapi.Document{"shop": parseAPI(t, asrc)}, false)
}
