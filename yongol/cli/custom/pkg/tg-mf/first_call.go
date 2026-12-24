//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what firstCall — 별칭들의 함수 names 가운데 하나를 부르는 첫 실행(없으면 nil)
package tgmf

import (
	"slices"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// firstCall returns the first of execs that calls one of the functions
// names through one of aliases, nil when none does.
func firstCall(execs []ast.Exec, aliases map[string]bool, names ...string) *ast.Exec {
	for i, e := range execs {
		if e.Func != nil && aliases[e.Func.Alias] && slices.Contains(names, e.Func.Name) {
			return &execs[i]
		}
	}
	return nil
}
