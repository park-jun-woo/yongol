//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonWhitespace — 공백·탭·줄바꿈을 모두 읽고 다른 글자(\f 포함)나 끝에서 멈춘다(커서 위치)
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONWhitespace(t *testing.T) {
	cases := []struct {
		in      string
		wantIdx int
		wantPos string
	}{
		{in: "", wantIdx: 0, wantPos: "1:1"},
		{in: "x ", wantIdx: 0, wantPos: "1:1"},
		{in: "  x", wantIdx: 2, wantPos: "1:3"},
		{in: " \t\r\n  1", wantIdx: 6, wantPos: "2:3"},
		{in: " \f", wantIdx: 1, wantPos: "1:2"},
		{in: "\n\n", wantIdx: 2, wantPos: "3:1"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		jsonWhitespace(r)
		pos := r.here()
		if got := fmt.Sprintf("%d:%d", pos.Line, pos.Col); r.idx != c.wantIdx || got != c.wantPos {
			t.Errorf("jsonWhitespace(%q): idx %d at %s; want idx %d at %s", c.in, r.idx, got, c.wantIdx, c.wantPos)
		}
	}
}
