//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonUnicode — \u 뒤 4자리와 대리쌍(\uXXXX 둘째)을 코드 포인트로(hurl 6.0.0처럼 | 결합: d840+dc00→U+10000), 16진 오류·둘째 \u 없음·틀린 쌍은 회복 불가(위치)
package hurl

import "testing"

func TestJSONUnicode(t *testing.T) {
	cases := []struct {
		in      string
		want    rune
		wantIdx int
		wantErr string
	}{
		{in: "0041", want: 'A', wantIdx: 4},
		{in: "00e9x", want: 'é', wantIdx: 4},
		{in: "d7ff", want: 0xd7ff, wantIdx: 4},
		{in: "e000", want: 0xe000, wantIdx: 4},
		{in: `d83d\ude00`, want: 0x1f600, wantIdx: 10},
		{in: `d800\udc00`, want: 0x10000, wantIdx: 10},
		{in: `d840\udc00`, want: 0x10000, wantIdx: 10},
		{in: `dbff\udfff`, want: 0xfffff, wantIdx: 10},
		{in: "zz", wantIdx: 1, wantErr: "1:1 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
		{in: "d83dx", wantIdx: 5, wantErr: "1:5 fatal Parsing literal: expecting '\\u'"},
		{in: "d83d", wantIdx: 4, wantErr: "1:5 fatal Parsing literal: expecting '\\u'"},
		{in: `d83d\uzz`, wantIdx: 7, wantErr: "1:7 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
		{in: `dc00\udc00`, wantIdx: 10, wantErr: "1:7 fatal Parsing unicode literal: Invalid unicode literal"},
		{in: `d800\u0041`, wantIdx: 10, wantErr: "1:7 fatal Parsing unicode literal: Invalid unicode literal"},
		{in: `d800\ue000`, wantIdx: 10, wantErr: "1:7 fatal Parsing unicode literal: Invalid unicode literal"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := jsonUnicode(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonUnicode(%q) = %U, idx %d, err %q; want %U, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
