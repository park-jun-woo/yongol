//ff:func feature=tangdown type=util control=selection
//ff:what Document.at — 원문 범위의 시작 위치(열을 모르면 그 줄의 첫 비공백 바이트)와 끝 위치(모르면 0)를 돌려준다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// at returns where s starts in d — its column, or the first non-blank
// byte of the line when the column is unknown (d.pos) — and where it ends
// (exclusive, line and column only; zero when unknown).
func (d *Document) at(s ast.Span) (diagnostic.Pos, diagnostic.Pos) {
	start := d.pos(s.Line)
	if s.Col > 0 {
		start.Col = s.Col
	}
	return start, diagnostic.Pos{Line: s.EndLine, Col: s.EndCol}
}
