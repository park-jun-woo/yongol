//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what execArg — do 문장의 이름 붙은 인자 하나(없으면 false)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// execArg returns the top-level argument of e named name, and whether e
// has one.
func execArg(e ast.Exec, name string) (ast.DoArg, bool) {
	for _, a := range e.Args {
		if a.Name == name {
			return a, true
		}
	}
	return ast.DoArg{}, false
}
