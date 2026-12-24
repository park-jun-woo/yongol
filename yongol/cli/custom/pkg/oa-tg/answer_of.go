//ff:func feature=oatg type=util control=selection
//ff:what answerOf — do 문이 tangstd response의 JSON·JSONStatus·NoContent면 응답 do로 펼친다(상태를 모르는 JSONStatus·그 밖은 거짓)
package oatg

import "net/http"

// answerOf flattens b when it is a response do the rules can judge:
// response.JSON (the operation's success status, its arguments as keys),
// response.JSONStatus with a number status literal (jsonStatusAnswer) or
// response.NoContent (204, no keys). Any other do, and a JSONStatus whose
// status is not a literal, gives false.
func answerOf(b boundExec) (answer, bool) {
	a := answer{Op: b.Op, Func: b.Exec.Func.Name, Pos: spanPos(b.Doc.Path, b.Exec.Func.Span, b.Exec)}
	switch {
	case b.Package != responsePackage:
		return answer{}, false
	case a.Func == "JSON":
		a.Status = successStatus(b.Op.Op)
		a.Keys = argKeys(b.Doc.Path, b.Exec.Args, b.Exec)
		return a, true
	case a.Func == "JSONStatus":
		return jsonStatusAnswer(a, b)
	case a.Func == "NoContent":
		a.Status = http.StatusNoContent
		return a, true
	default:
		return answer{}, false
	}
}
