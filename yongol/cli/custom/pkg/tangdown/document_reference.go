//ff:func feature=tangdown type=util control=sequence
//ff:what Document.reference — 경로 하나를 Reference로 만든다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// reference builds the Reference of steps read at the span at by owner.
func (d *Document) reference(steps []string, site, owner string, at ast.Span) Reference {
	pos, _ := d.at(at)
	return Reference{Doc: d.AST.Subject, Kind: d.Kind, Steps: steps, Site: site, Owner: owner, Pos: pos}
}
