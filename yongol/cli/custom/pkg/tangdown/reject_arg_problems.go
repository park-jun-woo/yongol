//ff:func feature=tangdown type=util control=sequence
//ff:what rejectArgProblems — 거절 do 하나의 code(정수 또는 맥락)·message(문자열 또는 맥락) 인자 문제
package tangdown

import (
	"fmt"
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// rejectArgProblems reports what is wrong with the arguments of the
// rejection e: code must be an integer literal or a context value (an
// int64 for errors.Response), message a string literal or a context
// value. A missing argument is reported at the statement, a wrong one at
// its value.
func rejectArgProblems(e ast.Exec) []finding {
	var out []finding
	whole := stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol)
	const advice = `Write {code: <integer status>, message: "<text>"}: errors.Response answers 500 instead when either is missing or of another kind`
	code, ok := execArg(e, rejectCode)
	_, intErr := strconv.ParseInt(code.Value, 10, 64)
	if !ok {
		out = append(out, finding{At: whole, Message: "rejection has no code argument", Advice: advice})
	} else if code.Kind != ast.CtxArg && (code.Kind != ast.NumberArg || intErr != nil) {
		out = append(out, finding{At: orLine(code.ValueSpan, e.Line), Message: fmt.Sprintf("rejection code %s is not an integer", argText(code)), Advice: advice})
	}
	msg, ok := execArg(e, rejectMsg)
	if !ok {
		out = append(out, finding{At: whole, Message: "rejection has no message argument", Advice: advice})
	} else if msg.Kind != ast.CtxArg && msg.Kind != ast.StringArg {
		out = append(out, finding{At: orLine(msg.ValueSpan, e.Line), Message: fmt.Sprintf("rejection message %s is not a string", argText(msg)), Advice: advice})
	}
	return out
}
