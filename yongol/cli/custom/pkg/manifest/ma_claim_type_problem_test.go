//ff:func feature=manifest type=test control=sequence
//ff:what maClaimTypeProblem — 빈 타입, 모르는 타입은 문제, 지원 타입은 빈 문자열
package manifest

import "testing"

func TestMaClaimTypeProblem(t *testing.T) {
	if maClaimTypeProblem("") == "" {
		t.Error("empty type: want a problem")
	}
	if maClaimTypeProblem("float") == "" {
		t.Error("unknown type: want a problem")
	}
	if p := maClaimTypeProblem("[]string"); p != "" {
		t.Errorf("supported type: got %q", p)
	}
}
