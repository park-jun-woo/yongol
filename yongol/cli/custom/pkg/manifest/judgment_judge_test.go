//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what judgment.judge — 구성 패닉(이름 없는 노드)·평가 오류(우선순위 순환)는 tangine 원문을 담은 MFV-056, 정상이면 모든 노드의 trace를 읽는다
package manifest

import (
	"strings"
	"testing"
)

func TestJudgmentJudge(t *testing.T) {
	for name, tc := range map[string]struct {
		rs   []rule
		want string
	}{
		"run error":   {[]rule{{ID: "A", Invariant: IDoc, Graph: true, Detect: mh01APIVersion, Supersedes: []RuleID{"A"}}}, "supersede"},
		"build panic": {[]rule{{ID: "", Invariant: IDoc, Graph: true, Detect: mh01APIVersion}}, "graph node without a name"},
	} {
		j := newJudgment(tc.rs, &Source{File: "manifest.yaml"})
		j.judge(tc.rs, &Facts{})
		if len(j.diags) != 1 || j.diags[0].Code != CodeInternal || !strings.Contains(j.diags[0].Message, tc.want) || len(j.invariants) != 0 {
			t.Errorf("%s: diags %v invariants %v, want one MFV-056 naming %q", name, j.diags, j.invariants, tc.want)
		}
	}
	ok := []rule{{ID: "A", Invariant: IDoc, Graph: true, Detect: mh01APIVersion}}
	j := newJudgment(ok, &Source{})
	f := &Facts{Findings: map[RuleID][]Finding{"A": {{Path: "apiVersion", Message: "m"}}}}
	j.judge(ok, f)
	if len(j.diags) != 1 || j.diags[0].Code != "A" || len(j.invariants) != 1 {
		t.Fatalf("diags %v invariants %v", j.diags, j.invariants)
	}
}
