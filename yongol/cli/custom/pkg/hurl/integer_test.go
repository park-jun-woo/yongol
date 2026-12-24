//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what integer — 부호 없는·음수 정수, "-" 뒤 숫자 없음은 그 자리 회복 가능, 앞자리 0은 회복 불가
package hurl

import "testing"

func TestInteger(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantIdx int
		wantErr string
	}{
		{in: "42", want: 42, wantIdx: 2},
		{in: "-5 ", want: -5, wantIdx: 2},
		{in: "-0", want: 0, wantIdx: 2},
		{in: "9223372036854775807", want: 9223372036854775807, wantIdx: 19},
		{in: "-", wantIdx: 1, wantErr: "1:2 recoverable Parsing literal: expecting 'natural'"},
		{in: "x", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'natural'"},
		{in: "--1", wantIdx: 2, wantErr: "1:2 recoverable Parsing literal: expecting 'natural'"},
		{in: "-01", wantIdx: 3, wantErr: "1:3 fatal Parsing literal: expecting 'natural'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := integer(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("integer(%q) = %d, idx %d, err %q; want %d, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
