//ff:func feature=tangdown type=util control=sequence
//ff:what funcAlias — do 문장이 부르는 함수의 별칭(함수가 없거나 별칭 없으면 "")
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// funcAlias returns the package alias of the function e calls, "" when it
// calls none or an unqualified name.
func funcAlias(e ast.Exec) string {
	if e.Func == nil {
		return ""
	}
	return e.Func.Alias
}
