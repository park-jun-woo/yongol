//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keyStringContent — 이스케이프와 키 글자를 이어 풀어 쓴다(연속 이스케이프, 키 글자 아님에서 멈춤, 없으면 ""), 잘못된 이스케이프는 회복 불가
package hurl

import "testing"

func TestKeyStringContent(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"ab\\:c d", "ab:c", "", 5},
		{"\\u{41}x{{", "Ax", "", 7},
		{"a\\\\b\\#", "a\\b#", "", 6},
		{"\\:\\:", "::", "", 4},
		{"", "", "", 0},
		{":", "", "", 0},
		{"a\\q", "", "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := keyStringContent(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("keyStringContent(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
