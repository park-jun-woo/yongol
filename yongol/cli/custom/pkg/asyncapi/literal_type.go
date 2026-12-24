//ff:func feature=asyncapi type=util control=selection
//ff:what literalType — do 인자에 글자로 적은 값의 JSON 형(수는 . e E가 없으면 integer). 맥락 참조는 빈 문자열
package asyncapi

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func literalType(a ast.DoArg) string {
	switch a.Kind {
	case ast.StringArg:
		return "string"
	case ast.NumberArg:
		if strings.ContainsAny(a.Value, ".eE") {
			return "number"
		}
		return "integer"
	case ast.BoolArg:
		return "boolean"
	case ast.NullArg:
		return "null"
	case ast.ObjectArg:
		return "object"
	case ast.ArrayArg:
		return "array"
	default:
		return ""
	}
}
