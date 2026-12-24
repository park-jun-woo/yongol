//ff:type feature=tgmf type=model
//ff:what argAt — 문서 경로와 문장 줄·열을 단 인자 하나(범위가 없을 때 위치로 쓴다)
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// argAt is one argument of a rule or do statement with the document path
// and the statement's line and column, used when the argument has no span.
type argAt struct {
	Arg       ast.DoArg
	Path      string
	Line, Col int
}
