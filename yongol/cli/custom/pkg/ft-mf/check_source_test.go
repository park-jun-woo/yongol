//ff:func feature=ftmf type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "=== <경로>" 줄에서 manifest와 app별 features로 나눠 파싱하고 Check한다
package ftmf

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "=== <path>" lines:
// manifest.yaml is the manifest, <app>/features.yaml the catalog of app
// <app>. It parses each (a parse diagnostic fails the test) and runs Check.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	var m *manifest.Document
	fts := map[string]*features.Document{}
	for _, f := range splitSource(t, src) {
		if f[0] == "manifest.yaml" {
			m = parseManifest(t, f[1])
			continue
		}
		app, _, _ := strings.Cut(f[0], "/")
		fts[app] = parseFeatures(t, f[0], f[1])
	}
	return Check(fts, m)
}
