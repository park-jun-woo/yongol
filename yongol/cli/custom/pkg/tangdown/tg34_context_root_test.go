//ff:func feature=tangdown type=test control=sequence
//ff:what tg34ContextRoot — 문서 어휘(current-claim·request·query·client·message·행 키·do 출력 키)에 없는 맥락 루트 줄을 찾는다
package tangdown

import "testing"

func TestTg34ContextRoot(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `진행` 은 {value: 맥락[\"current-claim\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n"+ // 16
		"- `열림` 은 {value: 맥락[\"orders\"][\"status\"], target: \"open\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n"+ // 17
		"- `같음` 은 {value: 맥락[\"jobs\"][\"id\"], target: 맥락[\"query\"][\"id\"]} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n\n"+ // 18
		"## tangdown:사안\n"+ // 20
		"- `단계` 의 경우에\n"+ // 21
		"  1. `진행` 은 일반 규칙이다\n\n"+ // 22
		"## tangdown:업무\n"+ // 24
		"- `Run` 을 한다면\n"+ // 25
		"  1. `config` 는 필수다\n"+ // 26
		"  2. {id: 맥락[\"request\"][\"id\"], ip: 맥락[\"client\"][\"ip\"]} 로 `모델`.`JobFind` 해서 {result: 맥락[\"jobs\"]} 에 쓴다\n"+ // 27
		"  3. {id: 맥락[\"nope\"]} 로 `외부`.`Log` 한다\n") // 28
	got := tg34ContextRoot(mustDoc(t, "services/x/Run.md", KindFlow, src))
	// Line 28's do argument 맥락["nope"] is TGV-041's (tangdown's package
	// check with hostContextKeys), not this rule's.
	expectLines(t, got, 17, 26)
	ruleMessage(t, got, `context root "orders" (in rule of "열림")`, `context root "config" (in requires of "Run")`)

	// A document with only a tangdown:내부 trigger (YGV-010) has no endpoint
	// roots: neither message nor request.
	ev := flowDoc("OnDone", "## tangdown:규칙\n"+ // 15
		"- `진행` 은 {value: 맥락[\"message\"][\"id\"], target: 맥락[\"request\"][\"id\"]} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n\n"+ // 16
		"## tangdown:사안\n- `단계` 의 경우에\n  1. `진행` 은 일반 규칙이다\n\n"+
		"## tangdown:내부\n- `job.done` 발생 시\n  1. `단계` 이면 한 번만 `외부`.`Log` 한다\n")
	got = tg34ContextRoot(mustDoc(t, "services/x/OnDone.md", KindFlow, ev))
	expectLines(t, got, 16, 16)
	ruleMessage(t, got, `context root "message"`, `context root "request"`)

	// A resource document reads any kebab-case root (row keys of its own
	// and parent tables), but not message.
	body := "## tangdown:규칙\n" + // 6
		"- `열림` 은 {value: 맥락[\"orders\"][\"status\"], target: \"open\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n" + // 7
		"- `주문 있음` 은 {value: 맥락[\"주문\"][\"x\"], target: \"y\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n" + // 8
		"- `메시지 있음` 은 {value: 맥락[\"message\"][\"x\"], target: \"y\"} 을 기준으로 하는 `외부`.`Equals` 쓰는 규칙이다\n\n" + // 9
		"## tangdown:사안\n- `생성 권한` 의 경우에\n  1. `열림` 은 일반 규칙이다\n"
	got = tg34ContextRoot(mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body)))
	expectLines(t, got, 8, 9)
	ruleMessage(t, got, `context root "주문"`, `context root "message"`)
	ruleClean(t, tg34ContextRoot)
}
