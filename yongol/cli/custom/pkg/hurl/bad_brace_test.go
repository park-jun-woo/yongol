//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what badBrace — {n} {n,} {n,m}(공백 허용)·이스케이프(\p{..} 포함)·중첩 문자 집합 안의 "{"는 -1, 그 밖의 "{"는 그 위치
package hurl

import "testing"

func TestBadBrace(t *testing.T) {
	cases := []struct {
		pattern string
		want    int
	}{
		{"", -1},
		{"abc", -1},
		{"a{2}", -1},
		{"a{2,}", -1},
		{"a{2,3}", -1},
		{"a{ 2 , 3 }", -1},
		{"a{2}b{3,4}", -1},
		{`a\{`, -1},
		{`a\{x`, -1},
		{`a\`, -1},
		{"[{]", -1},
		{`[\]{]`, -1},
		{`\pL{2}`, -1},
		{`\p{Greek}`, -1},
		{`\P{L}{2}`, -1},
		{`\x{41}`, -1},
		{`\b{start}`, -1},
		{`\p{Greek`, 2},
		{`\p`, -1},
		{"[[:alpha:]{]", -1},
		{"[a[b]{]", -1},
		{"[]{]", -1},
		{"[^]{]", -1},
		{"[^a]{", 4},
		{"[", -1},
		{"[^", -1},
		{"a{", 1},
		{"{}", 0},
		{"a{x}", 1},
		{"a{,3}", 1},
		{"a{2}b{", 5},
		{"[a]{", 3},
		{"a]{", 2},
	}
	for _, c := range cases {
		if got := badBrace(c.pattern); got != c.want {
			t.Errorf("badBrace(%q) = %d, want %d", c.pattern, got, c.want)
		}
	}
}
