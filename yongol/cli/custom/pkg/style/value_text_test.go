//ff:func feature=style type=test control=iteration dimension=1
//ff:what valueText — 주석을 빼고 공백 덩어리를 한 칸으로 줄이며 앞뒤 공백을 없애는지 본다
package style

import "testing"

func TestValueText(t *testing.T) {
	cases := []struct{ src, want string }{
		{"", ""},
		{" /* c */ ", ""},
		{"  a  /*c*/ b\n\tc ", "a b c"},
		{"a/*c*/b", "ab"},
		{"oklch(0.6 0.2 250)", "oklch(0.6 0.2 250)"},
		{"ui-sans-serif,\n    system-ui", "ui-sans-serif, system-ui"},
	}
	for _, tc := range cases {
		if got := valueText(lex([]byte(tc.src))); got != tc.want {
			t.Errorf("valueText(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}
