//ff:func feature=tangdown type=test-helper control=sequence
//ff:what infraFlow — 흐름 문서 `Op` 원문(진행 규칙, 넘겨받은 사안들, `가` 를 조건으로 do 하나를 하는 업무)을 만든다
package tangdown

// infraFlow returns flowDoc("Op", …) with the rule 진행 (외부.IsNotEmpty of
// request, line 16), the tangdown:사안 items in cases (from line 19) and the
// endpoint Op whose one do statement fires when case 가 holds.
func infraFlow(cases string) string {
	return flowDoc("Op", "## tangdown:규칙\n- `진행` 은 {value: 맥락[\"request\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n"+cases+
		"\n## tangdown:업무\n- `Op` 를 한다면\n  1. `가` 이면 `외부`.`Run` 한다\n")
}
