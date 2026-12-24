//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what oneOrMoreSpaces — 공백·탭을 하나 이상 읽어 돌려주고, 없거나 끝이면 커서에서 회복 불가 "expecting a space"
package hurl

import "testing"

func TestOneOrMoreSpaces(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: " \t x", want: " \t ", wantIdx: 3},
		{in: "\t", want: "\t", wantIdx: 1},
		{in: "a b", skip: 1, want: " ", wantIdx: 2},
		{in: "x", wantIdx: 0, wantErr: "1:1 fatal Parsing space: expecting a space"},
		{in: "\n ", wantIdx: 0, wantErr: "1:1 fatal Parsing space: expecting a space"},
		{in: "", wantIdx: 0, wantErr: "1:1 fatal Parsing space: expecting a space"},
		{in: "éb", skip: 1, wantIdx: 1, wantErr: "1:3 fatal Parsing space: expecting a space"},
		{in: "ab ", skip: 3, wantIdx: 3, wantErr: "1:4 fatal Parsing space: expecting a space"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		got, err := oneOrMoreSpaces(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("oneOrMoreSpaces(%q at %d) = %q, idx %d, err %q; want %q, idx %d, err %q",
				c.in, c.skip, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
