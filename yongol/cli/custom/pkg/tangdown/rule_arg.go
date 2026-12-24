//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what ruleArg — 규칙 인자 블록 {…}의 최상위 항목 가운데 이름이 name인 것
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// ruleArg returns the top-level entry of a rule's `{…}` arguments named
// name, and false when there is none.
func ruleArg(args []ast.DoArg, name string) (ast.DoArg, bool) {
	for _, a := range args {
		if a.Name == name {
			return a, true
		}
	}
	return ast.DoArg{}, false
}
