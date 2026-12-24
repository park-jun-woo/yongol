//ff:func feature=style type=test control=iteration dimension=1
//ff:what (*Sheet).pos — 바이트 위치를 파일·줄·바이트 열(1부터)로 바꾸는지 본다
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSheetPos(t *testing.T) {
	src := []byte("ab\nécd\n")
	s := &Sheet{File: "d/style.css", lines: lineStarts(src)}
	cases := []struct{ off, line, col int }{
		{0, 1, 1}, {1, 1, 2}, {2, 1, 3}, // the "\n" belongs to its line
		{3, 2, 1}, {5, 2, 3}, {7, 2, 5}, // "é" is two bytes
		{8, 3, 1}, // end of source
	}
	for _, tc := range cases {
		want := diagnostic.Pos{File: "d/style.css", Line: tc.line, Col: tc.col}
		if got := s.pos(tc.off); got != want {
			t.Errorf("pos(%d) = %+v, want %+v", tc.off, got, want)
		}
	}
}
