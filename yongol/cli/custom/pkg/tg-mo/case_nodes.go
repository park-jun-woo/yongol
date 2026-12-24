//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what caseNodes — 문서에서 이름이 같은 사안의 노드들
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// caseNodes returns the nodes of the case named name of d, or nil.
func caseNodes(d *tangdown.Document, name string) []ast.Node {
	for _, c := range d.AST.Cases {
		if c.Name == name {
			return c.Nodes
		}
	}
	return nil
}
