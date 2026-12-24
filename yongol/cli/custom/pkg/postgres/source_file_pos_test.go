//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.pos — 바이트 오프셋을 1부터 세는 줄·바이트 열로 바꾸는지(줄 처음·끝·여러 바이트 문자)
package postgres

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSourceFilePos(t *testing.T) {
	f := newSourceFile("x.sql", "ab\n가c\n")
	cases := []struct {
		offset    int
		line, col int
	}{
		{0, 1, 1},
		{1, 1, 2},
		{2, 1, 3}, // the newline itself belongs to line 1
		{3, 2, 1},
		{6, 2, 4}, // "c" after a 3-byte rune: column counts bytes
		{8, 3, 1}, // end of text, after the last newline
	}
	for _, tc := range cases {
		want := diagnostic.Pos{File: "x.sql", Line: tc.line, Col: tc.col}
		if got := f.pos(tc.offset); got != want {
			t.Errorf("pos(%d) = %+v, want %+v", tc.offset, got, want)
		}
	}
}
