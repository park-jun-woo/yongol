//ff:func feature=manifest type=test control=sequence
//ff:what newJudgment — 규칙 표를 ID로 색인한다
package manifest

import (
	"testing"
)

func TestNewJudgment(t *testing.T) {
	j := newJudgment(rules, &Source{})
	if len(j.index) != len(rules) {
		t.Fatalf("index %d, rules %d: rule IDs must be unique", len(j.index), len(rules))
	}
	if j.index["MFV-006"].Detect == nil {
		t.Error("MFV-006 not indexed")
	}
}
