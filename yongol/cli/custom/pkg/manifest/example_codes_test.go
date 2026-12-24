//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what exampleCodes — explain 예를 CLI와 같은 경로(Parse, 파싱 진단이 없으면 Check)로 돌려 나온 코드 집합을 돌려준다
package manifest

import "testing"

// exampleCodes runs src the way `yongl manifest check` does: Parse, then
// Check when parsing reported nothing, with brandFixture as the specs
// folder the brand image rules read. It returns the codes reported.
func exampleCodes(t *testing.T, src string) map[string]bool {
	t.Helper()
	doc, diags := Parse("manifest.yaml", []byte(src))
	if len(diags) == 0 {
		diags = Check(doc, Options{Dir: brandFixture(t)}).Diagnostics
	}
	got := map[string]bool{}
	for _, d := range diags {
		got[d.Code] = true
	}
	return got
}
