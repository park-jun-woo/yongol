//ff:func feature=oatg type=util control=selection
//ff:what argShape — do 인자 값의 꼴(맥락 참조는 ctxShape, 리터럴은 그 자체: 숫자는 . e E가 없으면 정수, 문자열은 그 값과 함께)
package oatg

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// argShape returns the shape of the do argument a of an operation
// document of o: ctxShape for a context reference, else the literal's own
// shape (a number without '.', 'e' or 'E' is an integer, as tangdown makes it
// int64; a string keeps its text).
func argShape(o operation, a ast.DoArg) shape {
	switch a.Kind {
	case ast.CtxArg:
		return ctxShape(o, a)
	case ast.StringArg:
		return shape{Type: "string", Literal: true, Value: a.Value}
	case ast.NumberArg:
		if strings.ContainsAny(a.Value, ".eE") {
			return shape{Type: "number"}
		}
		return shape{Type: "integer"}
	case ast.BoolArg:
		return shape{Type: "boolean"}
	case ast.NullArg:
		return shape{Type: "null"}
	case ast.ObjectArg:
		return shape{Type: "object"}
	case ast.ArrayArg:
		return shape{Type: "array"}
	default:
		return shape{}
	}
}
