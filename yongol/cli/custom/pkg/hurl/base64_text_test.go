//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what base64Text — base64 글·공백·탭·줄바꿈을 읽고 "=" 채움 뒤나 다른 글자 앞에서 멈추는지
package hurl

import "testing"

func TestBase64Text(t *testing.T) {
	cases := []struct {
		in  string
		idx int
	}{
		{"", 0},
		{"YW55", 4},
		{"YW55;", 4},
		{"YQ==;", 4},
		{"YQ==YQ", 4},
		{"==x", 2},
		{"ab cd\n\tef ;", 10},
		{"a+/9-", 4},
		{"é", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		base64Text(r)
		if r.idx != c.idx {
			t.Errorf("base64Text(%q) stopped at %d, want %d", c.in, r.idx, c.idx)
		}
	}
}
