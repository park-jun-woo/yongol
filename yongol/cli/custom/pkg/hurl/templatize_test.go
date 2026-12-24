//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what templatize — 글과 자리표시자 나누기, 외톨이 {, 이스케이프한 { 는 글, 닫히지 않은 {{는 end에서 회복 불가, 식 뒤 나머지는 무시 진단
package hurl

import (
	"fmt"
	"testing"
)

func TestTemplatize(t *testing.T) {
	cases := []struct {
		in, want, err, ignored string
	}{
		{"", "[]", "", "[]"},
		{"abc", `["abc"]`, "", "[]"},
		{"a{{x}}b", `["a" {{x@1:4}} "b"]`, "", "[]"},
		{"{{ newDate }}", `[{{newDate()@1:4}}]`, "", "[]"},
		{"é{{x}}", `["é" {{x@1:5}}]`, "", "[]"},
		{"a{b", `["a{b"]`, "", "[]"},
		{"a{", `["a{"]`, "", "[]"},
		{"\\u{7b}\\u{7b}x}}", `["{{x}}"]`, "", "[]"},
		{"{{x}y}}z", `[{{x@1:3}} "}z"]`, "", `[t.hurl:1:3: HUP-003 [check]: Hurl 6.0.0 reads "{{x}y}}" as {{x}} and ignores the rest]`},
		{"{{a b}}", `[{{a@1:3}}]`, "", `[t.hurl:1:3: HUP-003 [check]: Hurl 6.0.0 reads "{{a b}}" as {{a}} and ignores the rest]`},
		{"{{x", "[]", "1:4 fatal Parsing literal: expecting '}}'", "[]"},
		{"{{x}", "[]", "1:5 fatal Parsing literal: expecting '}}'", "[]"},
		{"{{}}", "[]", "1:3 fatal Parsing template variable: expecting a variable", "[]"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		chars, _ := delimitedChars(r, "")
		parts, err := templatize(r, chars, r.here())
		got := g3DescribeParts(parts)
		ignored := fmt.Sprint(*r.ignored)
		if got != c.want || describeError(err) != c.err || ignored != c.ignored {
			t.Errorf("templatize(%q) = %s, %q, ignored %s; want %s, %q, ignored %s", c.in, got, describeError(err), ignored, c.want, c.err, c.ignored)
		}
	}
}
