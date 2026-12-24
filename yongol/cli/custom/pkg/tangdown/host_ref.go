//ff:type feature=tangdown type=model
//ff:what HostRef — host 함수 참조 하나(문서, 별칭, 참조 경로, 이름, 종류, 위치)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// HostRef is one reference to a host function. The Registry key is
// Package + "." + Name. Package is empty when the alias is undeclared or
// missing (YGV-018, tangdown's own reference check).
type HostRef struct {
	Doc     string // subject of the referring document
	Alias   string
	Package string // See path of the alias
	Name    string
	Kind    HostKind
	Pos     diagnostic.Pos
}
