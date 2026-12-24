//ff:func feature=tgmo type=util control=sequence
//ff:what mismatchFinding — 꼴이 안 맞는 인자 하나의 진단(위치: 인자 값, 예약 루트 통째는 따로 알림)
package tgmo

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// mismatchFinding reports argument a of call c, of value kind v, going
// to parameter p of target kind t, at the argument's value.
func mismatchFinding(path string, c call, a ast.DoArg, p string, t targetKind, v valueKind) finding {
	pos := spanPos(path, a.ValueSpan, c.Exec.Line, c.Exec.Col)
	if v == valueRoot {
		return finding{Pos: pos, Message: fmt.Sprintf("argument %s of %s passes the whole reserved root %s to parameter %s of query %s", a.Name, funcName(c.Exec), argSource(a), p, c.Query.Name), Advice: "Pass the one field the parameter takes (맥락[\"request\"][\"<field>\"]), never a whole reserved root"}
	}
	return finding{Pos: pos, Message: fmt.Sprintf("argument %s of %s is %s (%s), but parameter %s of query %s takes %s", a.Name, funcName(c.Exec), argSource(a), v, p, c.Query.Name, t), Advice: "Pass a value of the parameter's kind: fix the field type in OpenAPI or the claim type, change the column type, or cast in the query (@x::text)"}
}
