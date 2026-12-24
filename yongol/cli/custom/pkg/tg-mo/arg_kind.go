//ff:func feature=tgmo type=util control=selection
//ff:what argKind — do 인자의 값 꼴(맥락 참조는 ctxKind, 리터럴은 그 자체: 숫자는 . e E가 없으면 정수)
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// argKind returns the value kind of do argument a of call c: ctxKind for
// a context reference, else the literal's own kind (a number without
// '.', 'e' or 'E' is an integer, as tangdown makes it int64).
func argKind(a ast.DoArg, c call, writers map[string][]*schema.Query, in *input) valueKind {
	switch a.Kind {
	case ast.CtxArg:
		return ctxKind(a, c, writers, in)
	case ast.StringArg:
		return valueString
	case ast.NumberArg:
		if strings.ContainsAny(a.Value, ".eE") {
			return valueNumber
		}
		return valueInteger
	case ast.BoolArg:
		return valueBool
	case ast.NullArg:
		return valueNull
	case ast.ObjectArg:
		return valueObject
	case ast.ArrayArg:
		return valueArray
	default:
		return valueUnknown
	}
}
