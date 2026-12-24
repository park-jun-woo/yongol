//ff:func feature=csst type=util control=iteration dimension=1
//ff:what classTokens — 요소 class 값의 토큰마다 이름과 그 토큰의 위치(값 안 줄·열을 센다)
package csst

import (
	"github.com/park-jun-woo/stml"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// classTokens gives the class tokens of el, each at its first byte: the
// class attribute value is scanned from its position, counting lines and
// bytes. An element without a class attribute gives none.
func classTokens(app string, el *stml.Element) []classUse {
	a, ok := classAttr(el)
	if !ok {
		return nil
	}
	var out []classUse
	line, col, start := a.ValuePos.Line, a.ValuePos.Col, -1
	var at diagnostic.Pos
	for i := 0; i <= len(a.Value); i++ {
		space := i == len(a.Value) || a.Value[i] == ' ' || a.Value[i] == '\t' || a.Value[i] == '\n' || a.Value[i] == '\r' || a.Value[i] == '\f'
		if !space && start < 0 {
			start, at = i, diagnostic.Pos{File: a.ValuePos.File, Line: line, Col: col}
		}
		if space && start >= 0 {
			out = append(out, classUse{App: app, Name: a.Value[start:i], Pos: at})
			start = -1
		}
		col++
		if i < len(a.Value) && a.Value[i] == '\n' {
			line, col = line+1, 1
		}
	}
	return out
}
