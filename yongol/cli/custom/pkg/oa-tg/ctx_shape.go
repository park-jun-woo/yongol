//ff:func feature=oatg type=util control=selection
//ff:what ctxShape — 맥락 참조 값의 꼴: request·query 둘째 단계는 그 op의 OpenAPI 입력 스키마, client의 ip·user-agent는 문자열, 그 밖은 모름
package oatg

import "github.com/tangine/tangcore/go/pkg/ast"

// ctxShape returns the shape of the context reference a in a document of
// operation o: a request or query input has the shape of its schema in o
// (requestSchema, schemaShape), client ip and user-agent are strings.
// Anything else (a whole root, current-claim, a do output or row key) is
// not traced here.
func ctxShape(o operation, a ast.DoArg) shape {
	switch {
	case a.Sub == "":
		return shape{}
	case isRequestRoot(a.Value):
		s := requestSchema(o, a.Value == rootRequest, a.Sub)
		if s == nil {
			return shape{}
		}
		return schemaShape(s)
	case a.Value == "client" && (a.Sub == "ip" || a.Sub == "user-agent"):
		return shape{Type: "string"}
	default:
		return shape{}
	}
}
