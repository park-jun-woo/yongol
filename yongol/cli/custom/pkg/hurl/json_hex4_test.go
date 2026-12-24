//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonHex4 — 16진 숫자 4개(대소문자)를 값으로, 넷째 뒤는 읽지 않고, 모자라거나 16진이 아니면 그 글자에서 회복 불가
package hurl

import "testing"

func TestJSONHex4(t *testing.T) {
	cases := []struct {
		in      string
		want    int
		wantIdx int
		wantErr string
	}{
		{in: "00aF", want: 0xaf, wantIdx: 4},
		{in: "FFFF0", want: 0xffff, wantIdx: 4},
		{in: "1234", want: 0x1234, wantIdx: 4},
		{in: "12g4", wantIdx: 3, wantErr: "1:3 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
		{in: "12", wantIdx: 2, wantErr: "1:3 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
		{in: "", wantIdx: 0, wantErr: "1:1 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := jsonHex4(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonHex4(%q) = %#x, idx %d, err %q; want %#x, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
