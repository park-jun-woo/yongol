//ff:func feature=style type=test control=iteration dimension=1
//ff:what significant — 공백·주석을 뺀 토큰만 순서대로 남기는지 본다
package style

import "testing"

func TestSignificant(t *testing.T) {
	cases := []struct{ src, want string }{
		{"", ""},
		{" /* c */ ", ""},
		{" a /*c*/ b ", "a|b"},
		{"f(x, y)", "f(|x|,|y|)"},
	}
	for _, tc := range cases {
		got := significant(lex([]byte(tc.src)))
		if paTexts(got) != tc.want || tc.want == "" && got != nil {
			t.Errorf("significant(%q) = %q (%v), want %q", tc.src, paTexts(got), got, tc.want)
		}
	}
}
