//ff:func feature=tangdown type=test control=sequence
//ff:what tg16StateColumn — 첫 전이와 다른 상태 열을 보는 전이 줄을 찾고 꼴이 깨진 전이는 넘긴다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTg16StateColumn(t *testing.T) {
	body := "## tangdown:규칙\n" + // 6
		"- `관리자` 는 {user: 맥락[\"current-claim\"], user-role: 맥락[\"current-claim\"][\"role\"], role: \"admin\"} 을 기준으로 하는 `정책`.`IsInRole` 쓰는 규칙이다\n" + // 7
		"- `초안` 은 {from: \"draft\", current-state: 맥락[\"jobs\"][\"status\"]} 을 기준으로 하는 `상태`.`IsCurrentState` 쓰는 규칙이다\n" + // 8
		"- `활성 상태` 는 {value: 맥락[\"jobs\"][\"state\"], target: \"active\"} 을 기준으로 하는 `식`.`Equals` 쓰는 규칙이다\n" + // 9
		"- `활성` 은 {from: \"active\", current-state: 맥락[\"jobs\"][\"status\"]} 을 기준으로 하는 `상태`.`IsCurrentState` 쓰는 규칙이다\n\n" + // 10
		"## tangdown:사안\n" + // 12
		"- `paused → active` 의 경우에\n" + // 13
		"  1. `관리자` 는 일반 규칙이다\n" + // 14
		"- `draft → active` 의 경우에\n" + // 15
		"  1. `초안` 은 일반 규칙이다\n" + // 16
		"- `active → done` 의 경우에\n" + // 17
		"  1. `활성 상태` 는 일반 규칙이다\n" + // 18
		"- `active → paused` 의 경우에\n" + // 19
		"  1. `활성` 은 일반 규칙이다\n" // 20
	d := mustDoc(t, "services/jobs.md", KindResource, ruleResourceDoc("jobs", body))
	d.AST.Sees = []ast.See{{Alias: "상태", Package: pathState}, {Alias: "식", Package: pathExpression}}
	got := tg16StateColumn(d)
	expectLines(t, got, 17)
	ruleMessage(t, got, `transition "active → done" tests column "state", but earlier transitions test "status"`)

	expectLines(t, tg16StateColumn(mustDoc(t, "services/x/Run.md", KindFlow, flowDoc("Run", ruleMinCase))))
	ruleClean(t, tg16StateColumn)
}
