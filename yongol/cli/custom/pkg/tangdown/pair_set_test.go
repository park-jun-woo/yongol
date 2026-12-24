//ff:func feature=tangdown type=test-helper control=sequence
//ff:what pairSet — specs 폴더를 locale로 ParseDir하고 파싱 진단이 있으면 시험을 멈춘다
package tangdown

import "testing"

// pairSet parses the specs folder dir in locale and fails t on any parse
// diagnostic.
func pairSet(t *testing.T, dir, locale string) *Set {
	t.Helper()
	set, diags := ParseDir(dir, locale)
	if len(diags) != 0 {
		t.Fatalf("%s (%s): parse diags %v", dir, locale, diags)
	}
	return set
}
