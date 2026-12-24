//ff:func feature=tangdown type=util control=selection
//ff:what argText — 진단 문구에 넣을 인자 값 표기(문자열은 따옴표, 객체·배열은 종류 이름)
package tangdown

import (
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// argText renders the value of a for a message: a string quoted, an
// object or array by its kind, null as null, anything else as written.
func argText(a ast.DoArg) string {
	switch a.Kind {
	case ast.StringArg:
		return strconv.Quote(a.Value)
	case ast.ObjectArg, ast.ArrayArg:
		return "(" + string(a.Kind) + ")"
	case ast.NullArg:
		return "null"
	}
	return a.Value
}
