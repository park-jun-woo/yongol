//ff:func feature=tgmo type=util control=selection
//ff:what argSource — do 인자 값을 문서에 쓴 꼴로(맥락["k"]["s"], 문자열은 따옴표, 객체·배열은 리터럴)
package tgmo

import (
	"fmt"
	"strconv"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// argSource writes the value of a as the document does, for messages.
func argSource(a ast.DoArg) string {
	switch a.Kind {
	case ast.CtxArg:
		if a.Sub == "" {
			return fmt.Sprintf("맥락[%q]", a.Value)
		}
		return fmt.Sprintf("맥락[%q][%q]", a.Value, a.Sub)
	case ast.StringArg:
		return strconv.Quote(a.Value)
	case ast.NullArg:
		return "null"
	case ast.ObjectArg:
		return "an object literal"
	case ast.ArrayArg:
		return "an array literal"
	default:
		return a.Value
	}
}
