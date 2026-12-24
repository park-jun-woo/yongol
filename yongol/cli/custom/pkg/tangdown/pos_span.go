//ff:func feature=tangdown type=util control=sequence
//ff:what posSpan — 진단 위치(줄·열)를 끝 모르는 ast.Span으로 바꾼다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// posSpan is the span starting at p with an unknown end, for a finding
// about something kept only as a position (a host or context reference).
func posSpan(p diagnostic.Pos) ast.Span {
	return ast.Span{Line: p.Line, Col: p.Col}
}
