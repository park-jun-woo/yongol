//ff:func feature=asyncapi type=util control=selection
//ff:what literalJSON — 글자로만 적은 값의 JSON 값. 안쪽 어디든 맥락 참조가 있으면 거짓
package asyncapi

import (
	"encoding/json"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func literalJSON(a ast.DoArg) (any, bool) {
	switch a.Kind {
	case ast.StringArg:
		return a.Value, true
	case ast.NumberArg:
		return json.Number(a.Value), true
	case ast.BoolArg:
		return a.Value == "true", true
	case ast.NullArg:
		return nil, true
	case ast.ObjectArg, ast.ArrayArg:
		return literalItems(a)
	default:
		return nil, false
	}
}
