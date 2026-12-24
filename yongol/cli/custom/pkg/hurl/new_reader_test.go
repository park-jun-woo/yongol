//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what newReader — rune마다 줄·바이트 열(끝 위치 포함), 시작 위치 반영, 다음 줄은 1열, 파일 이름·커서·무시 목록 공유
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestNewReader(t *testing.T) {
	cases := []struct {
		text     string
		start    diagnostic.Pos
		wantBuf  string
		wantLine string
		wantCol  string
	}{
		{text: "", start: diagnostic.Pos{File: "a.hurl", Line: 1, Col: 1}, wantBuf: "[]", wantLine: "[1]", wantCol: "[1]"},
		{text: "ab\ncd", start: diagnostic.Pos{File: "a.hurl", Line: 1, Col: 1}, wantBuf: "[97 98 10 99 100]", wantLine: "[1 1 1 2 2 2]", wantCol: "[1 2 3 1 2 3]"},
		{text: "é\nx", start: diagnostic.Pos{File: "b.hurl", Line: 3, Col: 5}, wantBuf: "[233 10 120]", wantLine: "[3 3 4 4]", wantCol: "[5 7 1 2]"},
		{text: "a\r\n", start: diagnostic.Pos{File: "c.hurl", Line: 1, Col: 1}, wantBuf: "[97 13 10]", wantLine: "[1 1 1 2]", wantCol: "[1 2 3 1]"},
		{text: "日\n\n", start: diagnostic.Pos{File: "d.hurl", Line: 7, Col: 2}, wantBuf: "[26085 10 10]", wantLine: "[7 7 8 9]", wantCol: "[2 5 1 1]"},
	}
	for _, c := range cases {
		ignored := &[]diagnostic.Diagnostic{}
		r := newReader(c.text, c.start, ignored)
		got := fmt.Sprintf("%s %d %v %v %v %v", r.file, r.idx, r.buf, r.line, r.col, r.ignored == ignored)
		want := fmt.Sprintf("%s 0 %s %s %s true", c.start.File, c.wantBuf, c.wantLine, c.wantCol)
		if got != want {
			t.Errorf("newReader(%q, %v) = %s; want %s", c.text, c.start, got, want)
		}
	}
}
