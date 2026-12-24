//ff:func feature=tgmo type=test control=sequence
//ff:what caseNodes — 이름이 같은 사안의 노드, 없으면 nil
package tgmo

import "testing"

func TestCaseNodes(t *testing.T) {
	_, d := scopeFixture(t, "`response`.`NoContent` 한다")
	if n := caseNodes(d, "내 판정"); len(n) != 1 || n[0].Checking == nil || n[0].Checking.Name != "행 있음" {
		t.Fatalf("nodes: %+v", n)
	}
	if n := caseNodes(d, "없음"); n != nil {
		t.Fatalf("none: %+v", n)
	}
}
