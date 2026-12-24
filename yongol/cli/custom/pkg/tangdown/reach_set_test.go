//ff:func feature=tangdown type=test-helper control=sequence
//ff:what reachSet — 전이 도달 시험용 Set(자원 contracts, 같은 패키지 사안 문서, 다른 패키지 op)
package tangdown

import "testing"

// reachSet builds a set of one resource document contracts (three
// transitions, a shared case 끝낼 수 있음 judging contracted → ended) and
// flow documents: services/contract/Close.md judges 자원.끝낼 수 있음,
// services/contract/Occupy.md judges 입주 가능 of the cases-only document
// services/contract/cases.md (which judges 자원.contracted → occupied),
// and services/other/Stray.md uses the name 입주 가능 from another
// package, so it reaches nothing.
func reachSet(t *testing.T) *Set {
	t.Helper()
	resource := ruleResourceDoc("contracts", "## tangdown:참조\n- `state` 는 `tangstd/state` 에서 참조한다\n\n"+
		"## tangdown:규칙\n"+
		"- `계약됨` 은 {from: \"contracted\", current-state: 맥락[\"contracts\"][\"status\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n"+
		"- `입주` 는 {from: \"occupied\", current-state: 맥락[\"contracts\"][\"status\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n\n"+
		"## tangdown:사안\n"+
		"- `contracted → occupied` 의 경우에\n  1. `계약됨` 은 일반 규칙이다\n"+
		"- `contracted → ended` 의 경우에\n  1. `계약됨` 은 일반 규칙이다\n"+
		"- `occupied → ended` 의 경우에\n  1. `입주` 는 일반 규칙이다\n"+
		"- `끝낼 수 있음` 의 경우에\n  1. `계약에서` 는 `contracted → ended` 판정 쓰는 일반 규칙이다\n")
	unless := func(cond string) string {
		return "  1. " + cond + " 이 아니면 {code: 409, message: \"Conflict\"} 로 `error`.`Response` 한다\n"
	}
	return &Set{Docs: []*Document{
		mustDoc(t, "services/contract/Close.md", KindFlow, flowDoc("Close", "## tangdown:업무\n- `Close` 를 한다면\n"+unless("`자원`.`끝낼 수 있음`"))),
		mustDoc(t, "services/contract/Occupy.md", KindFlow, flowDoc("Occupy", "## tangdown:업무\n- `Occupy` 를 한다면\n"+unless("`입주 가능`"))),
		mustDoc(t, "services/contract/cases.md", KindFlow, flowDoc("cases", "## tangdown:사안\n- `입주 가능` 의 경우에\n  1. `계약에서` 는 `자원`.`contracted → occupied` 판정 쓰는 일반 규칙이다\n")),
		mustDoc(t, "services/contracts.md", KindResource, resource),
		mustDoc(t, "services/other/Stray.md", KindFlow, flowDoc("Stray", "## tangdown:업무\n- `Stray` 를 한다면\n"+unless("`입주 가능`"))),
	}}
}
