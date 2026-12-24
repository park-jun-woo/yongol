//ff:func feature=tangdown type=test control=sequence
//ff:what tg39TangineFuncs — tangstd queue(`큐`)·auth(`인증`, nisabit Logout)·errors(`error`) 참조가 그 Funcs에 없거나 인자 이름이 어긋나면, tangstd에 없는 패키지를 참조하면 찾고, response.JSON(in: "*")의 아무 인자 이름은 받는다
package tangdown

import (
	"strings"
	"testing"
)

func TestTg39TangineFuncs(t *testing.T) {
	src := flowDoc("Run", minCase+"\n"+ // 15-20
		"## tangdown:업무\n"+ // 22
		"- `Run` 을 한다면\n"+ // 23
		"  1. `단계` 가 아니면 {code: 404, msg: \"x\"} 로 `error`.`Response` 한다\n"+ // 24
		"  2. `단계` 가 아니면 {code: 404, message: \"x\"} 로 `error`.`Response` 한다\n"+ // 25
		"  3. `단계` 가 아니면 `error`.`Teapot` 한다\n"+ // 26
		"  4. `단계` 이면 {msg: \"x\"} 로 `외부`.`Log` 한다\n"+ // 27
		"  5. {topic: \"post.published\", payload: {post-id: 1}} 로 `큐`.`Publish` 한다\n"+ // 28
		"  6. {topic: \"post.published\", post-id: 1} 로 `큐`.`Publish` 한다\n"+ // 29
		"  7. `큐`.`Send` 한다\n"+ // 30
		"  8. {password: \"x\"} 로 `인증`.`Nope` 한다\n"+ // 31
		"  9. {refresh-token: 맥락[\"request\"][\"refresh-token\"]} 로 `인증`.`Logout` 해서 {success: 맥락[\"out\"]} 에 쓴다\n"+ // 32
		"  10. {claims: 맥락[\"current-claim\"]} 로 `인증`.`IssueToken` 해서 {access-token: 맥락[\"token\"]} 에 쓴다\n") // 33
	got := tg39TangineFuncs(mustDoc(t, "services/x/Run.md", KindFlow, src))
	// See order: 큐 (tangstd/queue), 인증 (tangstd/auth), error (tangstd/errors).
	expectLines(t, got, 30, 29, 31, 32, 26, 24)
	ruleMessage(t, got, "큐.Send is not in the Funcs registry of "+pathQueue, `argument "post-id" of 큐.Publish is not an in: name of its Funcs Usage [topic payload delay priority]`, "인증.Nope is not in the Funcs registry of tangstd/auth", "인증.Logout is not in the Funcs registry of tangstd/auth", "error.Teapot is not in the Funcs registry of "+pathErrors, `argument "msg" of error.Response is not an in: name of its Funcs Usage [code message]`)

	// A tangstd path that is no tangstd package (line 12), and response.JSON
	// taking any argument names (in: "*").
	other := strings.NewReplacer("`결제` 는 `internal/pay`", "`결제` 는 `tangstd/nope`", "`자원` 은 `..`", "`출력` 은 `tangstd/response`").Replace(flowDoc("Run", minCase+"\n"+
		"## tangdown:업무\n"+
		"- `Run` 을 한다면\n"+
		"  1. {id: 1, anything: \"x\"} 로 `출력`.`JSON` 한다\n"))
	got = tg39TangineFuncs(mustDoc(t, "services/x/Run.md", KindFlow, other))
	expectLines(t, got, 12)
	ruleMessage(t, got, `tangstd package tangstd/nope of "결제" does not exist in the tangstd yongol generates with`)
	core := strings.Replace(flowDoc("Run", minCase+"\n"+
		"## tangdown:업무\n- `Run` 을 한다면\n"+
		"  1. {path: \"test\"} 로 `결제`.`InspectPath` 해서 {directory: 맥락[\"directory\"]} 에 쓴다\n"+
		"  2. {typo: \"test\"} 로 `결제`.`InspectPath` 한다\n"+
		"  3. `결제`.`Unknown` 한다\n"), "internal/pay", "tangdown/check", 1)
	got = tg39TangineFuncs(mustDoc(t, "services/x/Run.md", KindFlow, core))
	expectLines(t, got, 26, 25)
	ruleMessage(t, got, "결제.Unknown is not in the Funcs registry of tangdown/check", `argument "typo" of 결제.InspectPath is not an in: name of its Funcs Usage [path]`)
	ruleClean(t, tg39TangineFuncs)
}
