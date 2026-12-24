//ff:func feature=manifest type=test control=sequence
//ff:what graph.addRule — lint 규칙에는 프로젝트 면제(데이터 예외) 노드가 붙고 check 규칙은 면제할 수 없다
package manifest

import (
	"reflect"
	"testing"
)

func TestGraphAddRule(t *testing.T) {
	limits := "  rate_limit:\n    Login: {rate: 5, period: 1m}\n"
	r := testReport(t, baseManifest("", limits, ""), Options{Waive: map[RuleID]string{"MFL-008": "directly exposed server"}})
	if len(r.Diagnostics) != 0 {
		t.Fatalf("diagnostics %v, want none (MFL-008 waived)", r.Diagnostics)
	}
	if by, _ := suppressedBy(r, "MFL-008"); !reflect.DeepEqual(by, []string{"waiver: directly exposed server"}) {
		t.Errorf("MFL-008 suppressed by %v, want the waiver", by)
	}
	// A check rule has no waiver node: waiving it changes nothing.
	r = testReport(t, baseManifest("", "", ""), Options{Waive: map[RuleID]string{"MFV-023": "please"}})
	if got := diagCodes(r); !reflect.DeepEqual(got, []string{"MFV-023"}) || r.Generable {
		t.Fatalf("diagnostics %v generable %v, want [MFV-023] and not generable", got, r.Generable)
	}
}
