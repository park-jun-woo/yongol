//ff:func feature=oatg type=util control=sequence
//ff:what jsonStatusAnswer — JSONStatus do의 status 숫자와 body 객체 리터럴 키(객체 리터럴이 아니면 키를 모름, 상태가 리터럴이 아니면 거짓)
package oatg

import (
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// jsonStatusAnswer completes a, a response.JSONStatus do of b: its status
// is the number literal of the status argument (false when it is not one)
// and its keys are the fields of the body object literal. A missing body
// is the empty object; a body that is not an object literal (a context
// value) leaves the keys unknown.
func jsonStatusAnswer(a answer, b boundExec) (answer, bool) {
	st, ok := argNamed(b.Exec.Args, "status")
	n, err := strconv.Atoi(st.Value)
	if !ok || st.Kind != ast.NumberArg || err != nil {
		return answer{}, false
	}
	a.Status = n
	body, ok := argNamed(b.Exec.Args, "body")
	a.Opaque = ok && body.Kind != ast.ObjectArg
	a.Keys = argKeys(b.Doc.Path, body.Items, b.Exec)
	return a, true
}
