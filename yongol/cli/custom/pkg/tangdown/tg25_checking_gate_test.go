//ff:func feature=tangdown type=test control=sequence
//ff:what tg25CheckingGate — 관문 패턴 밖의 문서 간 판정 노드와 do 조건 `별칭`.`사안` 줄을 찾고 맞는 관문(일반 공유 판정 관문의 401·403 포함)·문서 간 판정 아닌 노드는 넘긴다
package tangdown

import "testing"

func TestTg25CheckingGate(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+ // 15
		"- `진행` 은 {value: 맥락[\"current-claim\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n"+ // 16
		"## tangdown:사안\n"+ // 18
		"- `권한 확인` 의 경우에\n"+ // 19
		"  1. `실행` 은 `자원`.`실행 권한` 판정 쓰는 일반 규칙이다\n"+ // 20
		"- `다른 확인` 의 경우에\n"+ // 21
		"  1. `진행` 은 일반 규칙이다\n"+ // 22
		"  2. `수정` 은 `자원`.`수정 권한` 판정 쓰는 일반 규칙이다\n"+ // 23
		"- `세션 확인` 의 경우에\n"+ // 24
		"  1. `세션` 은 `자원`.`세션 있음` 판정 쓰는 일반 규칙이다\n\n"+ // 25
		"## tangdown:업무\n"+ // 27
		"- `Run` 을 한다면\n"+ // 28
		"  1. `권한 확인` 이 아니면 {code: 403, message: \"Forbidden\"} 로 `error`.`Response` 한다\n"+ // 29
		"  2. `다른 확인` 이 아니면 {code: 403, message: \"no\"} 로 `error`.`Response` 한다\n"+ // 30
		"  3. `세션 확인` 이 아니면 {code: 401, message: \"Session has ended\"} 로 `error`.`Response` 한다\n"+ // 31
		"  4. `자원`.`편집 권한` 이 아니면 {code: 403, message: \"Forbidden\"} 로 `error`.`Response` 한다\n"+ // 32
		"  5. `자원`.`a → b` 이 아니면 {code: 403, message: \"Bad state\"} 로 `error`.`Response` 한다\n"+ // 33
		"  6. `자원`.`세션 있음` 이면 `외부`.`Log` 한다\n") // 34
	got := tg25CheckingGate(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 23, 33, 34)
	ruleMessage(t, got, `check "수정": case "다른 확인" mixes it with other general rules`, "do condition `자원`.`a → b`: refuses with code \"403\", want 409", "do condition `자원`.`세션 있음`: a resource case is used only as a gate")
	ruleClean(t, tg25CheckingGate)
}
