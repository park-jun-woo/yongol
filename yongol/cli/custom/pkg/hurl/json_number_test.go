//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonNumber — 부호·0·정수부·소수부·지수부(빈 지수 숫자 허용)를 원문대로, 정수부 없음은 회복 가능, "." 뒤 숫자 없음은 회복 불가
package hurl

import "testing"

func TestJSONNumber(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "0", want: "number:0@1:1", wantIdx: 1},
		{in: "-12,", want: "number:-12@1:1", wantIdx: 3},
		{in: "01", want: "number:0@1:1", wantIdx: 1},
		{in: "-0.5E+3]", want: "number:-0.5E+3@1:1", wantIdx: 7},
		{in: "3.14e10", want: "number:3.14e10@1:1", wantIdx: 7},
		{in: "2e-7x", want: "number:2e-7@1:1", wantIdx: 4},
		{in: "1e", want: "number:1e@1:1", wantIdx: 2},
		{in: "1E+", want: "number:1E+@1:1", wantIdx: 3},
		{in: "42x", want: "number:42@1:1", wantIdx: 2},
		{in: "[\n 7]", skip: 3, want: "number:7@2:2", wantIdx: 4},
		{in: "abc", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'number'"},
		{in: "", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'number'"},
		{in: "-x", want: ":@0:0", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'number'"},
		{in: "1.", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting 'digits'"},
		{in: "0.e5", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting 'digits'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonNumber(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonNumber(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
