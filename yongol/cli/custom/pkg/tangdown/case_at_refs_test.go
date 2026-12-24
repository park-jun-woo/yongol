//ff:func feature=tangdown type=test control=sequence
//ff:what caseAt.refs — 판정 노드가 쓰는 사안의 색인 열쇠(자원 문서 안 참조는 .. 패키지), 판정 없는 노드는 빠진다
package tangdown

import "testing"

func TestCaseAtRefs(t *testing.T) {
	index := reachSet(t).caseIndex()
	got := index[caseKey("services", "끝낼 수 있음")].refs()
	plain := index[caseKey("services", "contracted → ended")].refs()
	if len(got) != 1 || got[0] != caseKey("services", "contracted → ended") || len(plain) != 0 {
		t.Errorf("refs = %q, %q", got, plain)
	}
}
