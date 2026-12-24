//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what number — 정수·소수를 원문대로(종류·위치), 숫자 없음은 회복 가능, 앞자리 0·"." 뒤 숫자 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestNumber(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "12", want: "integer:12@1:1", wantIdx: 2},
		{in: "-3 ", want: "integer:-3@1:1", wantIdx: 2},
		{in: "0", want: "integer:0@1:1", wantIdx: 1},
		{in: "10", want: "integer:10@1:1", wantIdx: 2},
		{in: "1.5", want: "float:1.5@1:1", wantIdx: 3},
		{in: "-0.25x", want: "float:-0.25@1:1", wantIdx: 5},
		{in: "", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'number'"},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'number'"},
		{in: "-x", want: ":@0:0", wantIdx: 1, wantErr: "1:2 recoverable Parsing literal: expecting 'number'"},
		{in: "007", want: ":@0:0", wantIdx: 3, wantErr: "1:4 fatal Parsing literal: expecting 'natural'"},
		{in: "1.", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting 'decimal digits'"},
		{in: "1.x", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting 'decimal digits'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := number(r)
		got := fmt.Sprintf("%s:%s@%d:%d", v.Kind, v.Text, v.Line, v.Col)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("number(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
