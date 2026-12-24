//ff:func feature=stoa type=test-helper control=sequence
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "# api/openapi.yaml" 줄에서 나눠 프런트 폴더와 OpenAPI 문서로 읽고 Check한다(stml.Check 코드도 함께)
package stoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "# api/openapi.yaml"
// line into the frontend directory and the OpenAPI document of one app
// (paths under specs/<app>/), parses both and runs Check. It also gives the codes
// stml.Check reports on the frontend.
func checkSource(t *testing.T, src string) ([]diagnostic.Diagnostic, []string) {
	t.Helper()
	front, api, ok := strings.Cut(src, "# api/openapi.yaml\n")
	if !ok {
		t.Fatalf("example has no \"# api/openapi.yaml\" line:\n%s", src)
	}
	site, codes := parseSite(t, front)
	return Check(map[string]*stml.Site{"blog": site}, map[string]*openapi.Document{"blog": parseAPI(t, api)}), codes
}
