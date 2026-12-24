//ff:func feature=tgmo type=test control=sequence
//ff:what caseDir — 별칭 없으면 같은 폴더, .. 별칭이면 윗 폴더, 다른 별칭이면 없음
package tgmo

import "testing"

func TestCaseDir(t *testing.T) {
	_, d := scopeFixture(t, "`response`.`NoContent` 한다")
	if dir, ok := caseDir(d, ""); !ok || dir != "services/post" {
		t.Fatalf("same: %q %v", dir, ok)
	}
	if dir, ok := caseDir(d, "자원"); !ok || dir != "services" {
		t.Fatalf("parent: %q %v", dir, ok)
	}
	if _, ok := caseDir(d, "외부"); ok {
		t.Fatal("other package")
	}
}
