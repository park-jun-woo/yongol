//ff:func feature=tangdown type=util control=sequence
//ff:what Document.pos — 줄 번호로 위치를 만든다(열은 그 줄의 첫 비공백 바이트)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// pos returns the position of line in d. tangdown reports lines only, so the
// column is the first non-blank byte of the line (the statement's list
// marker), counted in bytes; 0 for an unknown line.
func (d *Document) pos(line int) diagnostic.Pos {
	return diagnostic.Pos{File: d.Path, Line: line, Col: lineCol(d.Source, line)}
}
