//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.requires — 문서의 사안·업무에 쓴 필수다 전부
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// requires lists every 필수다 of d's cases and endpoints.
func (d *Document) requires() []ast.Require {
	var all []ast.Require
	for _, c := range d.AST.Cases {
		all = append(all, c.Requires...)
	}
	for _, ep := range d.AST.Provides {
		all = append(all, ep.Requires...)
	}
	return all
}
