//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what argNames — do 인자 이름들을 squash 꼴 집합으로
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// argNames returns the squashed names of the arguments of e.
func argNames(e ast.Exec) map[string]bool {
	out := map[string]bool{}
	for _, a := range e.Args {
		out[squash(a.Name)] = true
	}
	return out
}
