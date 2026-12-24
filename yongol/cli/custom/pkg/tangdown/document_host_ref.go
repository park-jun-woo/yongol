//ff:func feature=tangdown type=util control=sequence
//ff:what Document.hostRef — 참조 하나를 HostRef로 만든다(별칭의 참조 경로를 붙인다)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// hostRef builds the HostRef of ref used as kind at line.
func (d *Document) hostRef(ref ast.Ref, kind HostKind, line int) HostRef {
	pkg, _ := d.seePath(ref.Alias)
	at, _ := d.at(orLine(ref.Span, line))
	return HostRef{Doc: d.AST.Subject, Alias: ref.Alias, Package: pkg, Name: ref.Name, Kind: kind, Pos: at}
}
