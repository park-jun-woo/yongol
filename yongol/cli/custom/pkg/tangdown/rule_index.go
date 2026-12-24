//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what ruleIndex — 규칙 절의 규칙을 이름으로 찾는 맵
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// ruleIndex maps each tangdown:규칙 name to its rule (the first one when a
// name repeats; tangdown reports the duplicate).
func ruleIndex(a *ast.Document) map[string]*ast.InlineRule {
	out := map[string]*ast.InlineRule{}
	for i := range a.Rules {
		if _, ok := out[a.Rules[i].Name]; !ok {
			out[a.Rules[i].Name] = &a.Rules[i]
		}
	}
	return out
}
