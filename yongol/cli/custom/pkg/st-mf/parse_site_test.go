//ff:func feature=stmf type=test-helper control=iteration dimension=1
//ff:what parseSite — 시험용 프런트 예시를 stml.ParseDir로 읽는다(파싱 진단이 check면 실패). stml.Check 진단 코드도 함께
package stmf

import (
	"testing"

	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseSite parses a frontend example and fails the test when it does not
// parse. It also gives the codes stml.Check reports on it.
func parseSite(t *testing.T, example string) (*stml.Site, []string) {
	t.Helper()
	site, diags := stml.ParseDir(exampleDir(t, example))
	var codes []string
	for _, d := range append(diags, stml.Check(site)...) {
		codes = append(codes, d.Code)
	}
	if !diagnostic.Generable(diags) {
		t.Fatalf("stml parse: %v", diags)
	}
	return site, codes
}
