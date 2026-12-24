//ff:func feature=oatg type=test-helper control=sequence
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "# services/…" 주석에서 나눠 OpenAPI 문서와 op 문서로 파싱하고 Check한다
package oatg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml into the OpenAPI document
// of one app (after "# api/openapi.yaml", under specs/<app>/) and one flow
// document named by its "# services/<feature>/<Op>.md" comment line,
// parses both and runs Check.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	asrc, dsrc, ok := strings.Cut(src, "\n# services/")
	path, body, _ := strings.Cut(dsrc, "\n")
	if !ok || !strings.HasPrefix(asrc, "# api/openapi.yaml\n") {
		t.Fatalf("example has no \"# api/openapi.yaml\" or \"# services/<feature>/<Op>.md\" line:\n%s", src)
	}
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/"+path, body)}}
	return Check(set, map[string]*openapi.Document{"shop": parseAPI(t, asrc)}, nil)
}
