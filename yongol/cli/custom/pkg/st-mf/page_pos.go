//ff:func feature=stmf type=util control=sequence
//ff:what pagePos — 페이지 뿌리 요소 위치(뿌리가 없으면 파일)
package stmf

import (
	"github.com/park-jun-woo/stml"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// pagePos returns the position of the page's root element, or the page
// file when it has no root.
func pagePos(p *stml.Page) diagnostic.Pos {
	if p.Root == nil {
		return diagnostic.Pos{File: p.File}
	}
	return p.Root.Pos
}
