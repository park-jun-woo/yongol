//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what newReader — 글을 rune으로 나누고 rune마다 줄·열(바이트)을 매긴 reader를 만든다
package hurl

import (
	"unicode/utf8"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// newReader makes a reader over text whose first rune sits at start. Lines
// after the first start at column 1. ignored is shared with the caller.
func newReader(text string, start diagnostic.Pos, ignored *[]diagnostic.Diagnostic) *reader {
	buf := []rune(text)
	r := &reader{file: start.File, buf: buf, line: make([]int, len(buf)+1), col: make([]int, len(buf)+1), ignored: ignored}
	line, col := start.Line, start.Col
	for i, c := range buf {
		r.line[i], r.col[i] = line, col
		col += utf8.RuneLen(c)
		if c == '\n' {
			line, col = line+1, 1
		}
	}
	r.line[len(buf)], r.col[len(buf)] = line, col
	return r
}
