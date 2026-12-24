//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonTrailingComma — 첫 원소 앞은 아무것도 읽지 않고, 그 뒤는 ","를 읽되 공백 뒤 닫는 괄호면 쉼표 위치에서 회복 불가 "trailing comma"
package hurl

import "testing"

func TestJSONTrailingComma(t *testing.T) {
	cases := []struct {
		in      string
		closing rune
		count   int
		wantIdx int
		wantErr string
	}{
		{in: ",]", closing: ']', count: 0, wantIdx: 0},
		{in: ", 1]", closing: ']', count: 1, wantIdx: 1},
		{in: ",", closing: ']', count: 2, wantIdx: 1},
		{in: ", }", closing: ']', count: 1, wantIdx: 1},
		{in: ",]", closing: ']', count: 1, wantIdx: 1, wantErr: "1:1 fatal Parsing JSON: trailing comma is not allowed"},
		{in: ", \n\t\r}", closing: '}', count: 3, wantIdx: 1, wantErr: "1:1 fatal Parsing JSON: trailing comma is not allowed"},
		{in: "x", closing: ']', count: 1, wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting ','"},
		{in: "", closing: '}', count: 1, wantIdx: 0, wantErr: "1:1 fatal Parsing literal: expecting ','"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		err := jsonTrailingComma(r, c.closing, c.count)
		if r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonTrailingComma(%q, %q, %d): idx %d, err %q; want idx %d, err %q",
				c.in, c.closing, c.count, r.idx, describeError(err), c.wantIdx, c.wantErr)
		}
	}
}
