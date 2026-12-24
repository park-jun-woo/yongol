//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what natural — 0·여러 자리·uint64 최댓값을 읽고, 숫자 없음·끝은 회복 가능, 앞자리 0·uint64 넘침은 둘째 글자에서 회복 불가
package hurl

import "testing"

func TestNatural(t *testing.T) {
	cases := []struct {
		in      string
		want    uint64
		wantIdx int
		wantErr string
	}{
		{in: "0", want: 0, wantIdx: 1},
		{in: "10x", want: 10, wantIdx: 2},
		{in: "0 1", want: 0, wantIdx: 1},
		{in: "18446744073709551615", want: 18446744073709551615, wantIdx: 20},
		{in: "", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'natural'"},
		{in: "x1", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'natural'"},
		{in: "-1", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'natural'"},
		{in: "007", wantIdx: 3, wantErr: "1:2 fatal Parsing literal: expecting 'natural'"},
		{in: "18446744073709551616", wantIdx: 20, wantErr: "1:2 fatal Parsing literal: expecting 'natural'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := natural(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("natural(%q) = %d, idx %d, err %q; want %d, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
