//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what escapeEnd — 보통 이스케이프는 다음 바이트, \p{..} \x{..} \b{..}는 "}", 닫히지 않으면 다음 바이트
package hurl

import "testing"

func TestEscapeEnd(t *testing.T) {
	cases := []struct {
		pattern string
		i, want int
	}{
		{`\d`, 0, 1},
		{`a\{2}`, 1, 2},
		{`\p{Greek}x`, 0, 8},
		{`\x{41}`, 0, 5},
		{`\B{end}`, 0, 6},
		{`\p{Greek`, 0, 1},
		{`\pL`, 0, 1},
		{`\`, 0, 1},
	}
	for _, c := range cases {
		if got := escapeEnd(c.pattern, c.i); got != c.want {
			t.Errorf("escapeEnd(%q, %d) = %d, want %d", c.pattern, c.i, got, c.want)
		}
	}
}
