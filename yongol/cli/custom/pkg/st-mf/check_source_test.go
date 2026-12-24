//ff:func feature=stmf type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "=== <경로>" 줄에서 manifest와 app별 프런트·OpenAPI로 나눠 읽고 Check한다(stml.Check 코드도 함께)
package stmf

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "=== <path>" lines:
// manifest.yaml is the manifest, <app>/frontend the STML site of app
// <app> and <app>/api/openapi.yaml its OpenAPI document. It parses each
// (a parse problem fails the test) and runs Check. It also gives the
// codes stml.Check reports on the sites.
func checkSource(t *testing.T, src string) ([]diagnostic.Diagnostic, []string) {
	t.Helper()
	var m *manifest.Document
	var codes []string
	sites := map[string]*stml.Site{}
	apis := map[string]*openapi.Document{}
	for _, f := range splitSource(t, src) {
		app, rest, _ := strings.Cut(f[0], "/")
		switch {
		case f[0] == "manifest.yaml":
			m = parseManifest(t, f[1])
		case rest == "frontend":
			site, cs := parseSite(t, f[1])
			sites[app], codes = site, append(codes, cs...)
		case rest == "api/openapi.yaml":
			apis[app] = parseAPI(t, f[1])
		default:
			t.Fatalf("example part %q is none of manifest.yaml, <app>/frontend, <app>/api/openapi.yaml", f[0])
		}
	}
	return Check(sites, apis, m), codes
}
