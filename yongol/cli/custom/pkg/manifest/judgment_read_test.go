//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what judgment.read — 불변식 판정: check 반박이 서면 그 불변식은 0 이하, lint 반박은 check 불변식을 건드리지 않는다
package manifest

import "testing"

func TestJudgmentRead(t *testing.T) {
	r := testReport(t, baseManifest("", "  rate_limit:\n    Signup: {rate: 5, period: 1m}\n", ""), Options{})
	verdict := map[string]float64{}
	for _, v := range r.Invariants {
		verdict[string(v.Invariant)+"/"+string(v.Level)] = v.Verdict
	}
	if verdict["I-ABUSE/check"] > 0 {
		t.Errorf("I-ABUSE/check = %v, want <= 0 (MFV-024 stands)", verdict["I-ABUSE/check"])
	}
	if verdict["I-ABUSE/lint"] > 0 {
		t.Errorf("I-ABUSE/lint = %v, want <= 0 (MFL-008 stands)", verdict["I-ABUSE/lint"])
	}
	if verdict["I-AUTH/check"] <= 0 {
		t.Errorf("I-AUTH/check = %v, want > 0", verdict["I-AUTH/check"])
	}
}
