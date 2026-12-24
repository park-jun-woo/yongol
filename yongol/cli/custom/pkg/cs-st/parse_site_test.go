//ff:func feature=csst type=test-helper control=sequence
//ff:what parseSite — 시험용 프런트 예시(첫 "<!-- path -->" 줄까지는 page.html)를 stml.ParseDir로 읽는다(check 파싱 진단이 있으면 실패)
package csst

import (
	"testing"

	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseSite parses a frontend example and fails the test on a check-level
// parse diagnostic.
func parseSite(t *testing.T, example string) *stml.Site {
	t.Helper()
	site, diags := stml.ParseDir(exampleDir(t, example))
	if !diagnostic.Generable(diags) {
		t.Fatalf("stml parse: %v", diags)
	}
	return site
}
