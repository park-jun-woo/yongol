//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what checkRegex — hurlfmt 6.0.0이 받는 식은 "", 거부하는 식은 Rust regex 문구(반복이 아닌 "{" 포함)와 Go 오류 원문(Go가 받는 "{"는 원문 없음)
package hurl

import "testing"

// TestCheckRegex uses patterns whose verdict was taken from hurlfmt 6.0.0
// ("body matches /.../").
func TestCheckRegex(t *testing.T) {
	cases := []struct {
		pattern string
		want    string
		basis   string
	}{
		{"", "", ""},
		{"a+b", "", ""},
		{"a{2,3}", "", ""},
		{"[{]", "", ""},
		{`a\{`, "", ""},
		{`\p{Greek}`, "", ""},
		{"[[:alpha:]{]", "", ""},
		{"a**", "", ""},
		{"a{1001}", "", ""},
		{"a{2}{3}", "", ""},
		{"[a--b]", "", ""},
		{"(?x) a { 2 }", "", ""},
		{"a{", "unclosed counted repetition", ""},
		{".*?{", "unclosed counted repetition", ""},
		{"a{x}", "repetition quantifier expects a valid decimal", ""},
		{"a{,3}", "repetition quantifier expects a valid decimal", ""},
		{"(a", "unclosed group", "error parsing regexp: missing closing ): `(a`"},
		{"[a", "unclosed character class", "error parsing regexp: missing closing ]: `[a`"},
		{"{2}", "repetition operator missing expression", "error parsing regexp: missing argument to repetition operator: `{2}`"},
		{"x{2,1}", "invalid repetition count range, the start must be <= the end", "error parsing regexp: invalid repeat count: `{2,1}`"},
		{`\8`, "backreferences are not supported", "error parsing regexp: invalid escape sequence: `\\8`"},
		{"(?y)a", "unrecognized flag", "error parsing regexp: invalid or unsupported Perl syntax: `(?y`"},
	}
	for _, c := range cases {
		if got, basis := checkRegex(c.pattern); got != c.want || basis != c.basis {
			t.Errorf("checkRegex(%q) = %q, %q; want %q, %q", c.pattern, got, basis, c.want, c.basis)
		}
	}
}
