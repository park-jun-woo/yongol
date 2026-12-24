//ff:func feature=style type=test control=iteration dimension=1
//ff:what unquote — CSS 문자열 토큰의 따옴표만 떼고 이스케이프는 그대로 두는지 본다
package style

import "testing"

func TestUnquote(t *testing.T) {
	cases := []struct{ in, want string }{
		{`"tailwindcss"`, "tailwindcss"},
		{`'../style.css'`, "../style.css"},
		{`""`, ""},
		{`"a\"b"`, `a\"b`},
	}
	for _, tc := range cases {
		if got := unquote(tc.in); got != tc.want {
			t.Errorf("unquote(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
