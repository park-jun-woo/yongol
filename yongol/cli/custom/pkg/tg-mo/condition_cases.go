//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what conditionCases — 실행 문장들이 조건으로 쓴 사안(별칭.이름)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// conditionCases returns the condition cases of execs as alias.name ("."
// prefixed name for a case of the same package).
func conditionCases(execs []ast.Exec) map[string]bool {
	out := map[string]bool{}
	for _, e := range execs {
		if e.Node != "" {
			out[e.NodeAlias+"."+e.Node] = true
		}
	}
	return out
}
