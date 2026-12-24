//ff:func feature=tangdown type=test control=sequence
//ff:what tg35RequireOpenAPI — 사안·업무의 `request`·`query` 는 필수다 를 찾고 client·current-claim·message·do 출력의 필수다 는 넘긴다
package tangdown

import "testing"

func TestTg35RequireOpenAPI(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n\n"+ // 16
		"## tangdown:사안\n"+ // 18
		"- `단계` 의 경우에\n"+ // 19
		"  1. `query` 는 필수다\n"+ // 20
		"  2. `client` 는 필수다\n"+ // 21
		"  3. `진행` 은 일반 규칙이다\n\n"+ // 22
		"## tangdown:업무\n"+ // 24
		"- `Run` 을 한다면\n"+ // 25
		"  1. `request` 는 필수다\n"+ // 26
		"  2. `current-claim` 은 필수다\n"+ // 27
		"  3. `단계` 이면 `외부`.`Run` 한다\n") // 28
	got := tg35RequireOpenAPI(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 20, 26)
	ruleMessage(t, got, `"query" is required here`, `"request" is required here, but the bridge always fills it from the request; whether a request input is required is OpenAPI's to say (이 값의 필수 여부는 OpenAPI가 정한다)`)
	ruleClean(t, tg35RequireOpenAPI)
}
