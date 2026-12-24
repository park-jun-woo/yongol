//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what zeroOrMoreSpaces — 커서의 공백·탭을 모두 읽어 돌려주고, 없으면 빈 글(커서 그대로)
package hurl

import "testing"

func TestZeroOrMoreSpaces(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
	}{
		{in: "  \tx", want: "  \t", wantIdx: 3},
		{in: "x", want: "", wantIdx: 0},
		{in: "", want: "", wantIdx: 0},
		{in: " \n ", want: " ", wantIdx: 1},
		{in: " ", want: "", wantIdx: 0},
		{in: "a \t", skip: 1, want: " \t", wantIdx: 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		if got := zeroOrMoreSpaces(r); got != c.want || r.idx != c.wantIdx {
			t.Errorf("zeroOrMoreSpaces(%q at %d) = %q, idx %d; want %q, idx %d", c.in, c.skip, got, r.idx, c.want, c.wantIdx)
		}
	}
}
