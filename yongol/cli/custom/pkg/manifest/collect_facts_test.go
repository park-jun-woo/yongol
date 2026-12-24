//ff:func feature=manifest type=test control=sequence
//ff:what collectFacts — 발견이 있는 규칙만 담고 면제 조건과 면제 목록을 함께 담는다
package manifest

import "testing"

func TestCollectFacts(t *testing.T) {
	in := testInput(t, "kind: Project\n")
	f := collectFacts(rules[:2], in, Options{Waive: map[RuleID]string{"X": "y"}})
	if len(f.Findings) != 1 || len(f.Findings["MFV-001"]) != 1 {
		t.Fatalf("findings %v, want only MFV-001", f.Findings)
	}
	if f.Waived["X"] != "y" || !f.Cond.NoCookie || f.Cond.FrontOff {
		t.Errorf("facts %+v", f)
	}
}
