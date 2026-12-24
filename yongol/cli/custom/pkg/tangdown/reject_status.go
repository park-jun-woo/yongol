//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what rejectStatus — 거절 do의 code 인자가 숫자면 그 값(아니면 "")
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// rejectStatus returns the digits of e's code argument when it is a
// number literal, and "" otherwise (missing, a string or a ctx value).
func rejectStatus(e ast.Exec) string {
	for _, a := range e.Args {
		if a.Name == rejectCode && a.Kind == ast.NumberArg {
			return a.Value
		}
	}
	return ""
}
