//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what tg24RejectNode — 반박 규칙 아닌 노드(또는 없는 노드)에 붙은 거절 실행 줄을 찾는다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTg24RejectNode(t *testing.T) {
	src := flowDoc("Run", "## tangdown:규칙\n"+
		"- `진행` 은 `흐름`.`Always` 쓰는 규칙이다\n"+ // 16
		"- `막힘` 은 `흐름`.`Always` 쓰는 규칙이다\n\n"+ // 17
		"## tangdown:사안\n"+ // 19
		"- `단계` 의 경우에\n"+ // 20
		"  - `진행` 은 일반 규칙이다\n"+ // 21
		"  - `막힘` 은 반박 규칙이다\n"+ // 22
		"  - `막힘` 이면 `진행` 무효다\n"+ // 23
		"  - `막힘` 이면 `거절`.`NotFound` 한다\n"+ // 24
		"  - `진행` 이면 `거절`.`Conflict` 한다\n"+ // 25
		"  - `없음` 이면 `거절`.`Gone` 한다\n"+ // 26
		"  - `진행` 이면 `외부`.`Send` 한다\n"+ // 27
		"  - `진행` 이면 `외부`.`Undo` 로 되돌린다\n"+ // 28
		"  - `진행` 이면 `단계` 진행한다\n") // 29
	got := tg24RejectNode(mustDoc(t, "services/x/Run.md", KindFlow, src))
	expectLines(t, got, 25, 26)
	ruleMessage(t, got, `reject Conflict is attached to "진행", which is not a counter rule`, `reject Gone is attached to "없음"`)

	// The parser always fills Func of a do edge; a bare do edge is skipped.
	d := &Document{AST: &ast.Document{Cases: []ast.Case{{Execs: []ast.Exec{{Kind: ast.DoExec, Node: "진행", Line: 3}}}}}}
	expectLines(t, tg24RejectNode(d))
	ruleClean(t, tg24RejectNode)
}
