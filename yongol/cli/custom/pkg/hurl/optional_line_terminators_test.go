//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what optionalLineTerminators — 빈 줄·공백 줄·주석 줄을 모두 건너뛰고, 내용 있는 줄은 줄 첫머리로 되돌려 남긴다
package hurl

import "testing"

func TestOptionalLineTerminators(t *testing.T) {
	cases := []struct {
		in      string
		wantIdx int
	}{
		{in: "", wantIdx: 0},
		{in: "GET", wantIdx: 0},
		{in: "\n\n# c\n  \nGET", wantIdx: 9},
		{in: "\r\n\t# x\r\n", wantIdx: 8},
		{in: "\n  x", wantIdx: 1},
		{in: "# only", wantIdx: 6},
		{in: "  ", wantIdx: 2},
		{in: "\r", wantIdx: 0},
		{in: "\n\rx", wantIdx: 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		optionalLineTerminators(r)
		if r.idx != c.wantIdx || len(*r.ignored) != 0 {
			t.Errorf("optionalLineTerminators(%q): idx %d, ignored %v; want idx %d, none ignored",
				c.in, r.idx, *r.ignored, c.wantIdx)
		}
	}
}
