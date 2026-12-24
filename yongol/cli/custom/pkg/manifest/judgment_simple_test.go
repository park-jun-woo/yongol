//ff:func feature=manifest type=test control=sequence
//ff:what judgment.simple — 단순 규칙의 발견만 진단이 되고 그래프 규칙의 발견은 건너뛴다
package manifest

import (
	"testing"
)

func TestJudgmentSimple(t *testing.T) {
	rs := []rule{
		{ID: "S", Detect: mh01APIVersion},
		{ID: "G", Graph: true, Detect: mh01APIVersion},
	}
	j := newJudgment(rs, &Source{})
	j.simple(&Facts{Findings: map[RuleID][]Finding{"S": {{Path: "a"}}, "G": {{Path: "b"}}}})
	if len(j.diags) != 1 || j.diags[0].Code != "S" {
		t.Fatalf("diags %v, want one from S", j.diags)
	}
}
