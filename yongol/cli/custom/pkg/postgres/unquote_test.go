//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what unquote — 따옴표 한 쌍의 내용을 겹친 따옴표는 하나로 돌려주고, 짧거나 짝이 틀리거나 홀 따옴표가 낀 꼴은 거절하는지
package postgres

import "testing"

func TestUnquote(t *testing.T) {
	cases := []struct {
		s      string
		q      byte
		want   string
		wantOK bool
	}{
		{"'x'", '\'', "x", true},
		{"''", '\'', "", true},
		{"'it''s'", '\'', "it's", true},
		{`"a""b"`, '"', `a"b`, true},
		{"'", '\'', "", false},
		{"x'", '\'', "", false},
		{"'x", '\'', "", false},
		{`"x"`, '\'', "", false},
		{"'a'b'", '\'', "", false},
		{"'a'\n'b'", '\'', "", false},
	}
	for _, tc := range cases {
		got, ok := unquote(tc.s, tc.q)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("unquote(%q, %q) = (%q, %v), want (%q, %v)", tc.s, tc.q, got, ok, tc.want, tc.wantOK)
		}
	}
}
