//ff:func feature=style type=test control=iteration dimension=1
//ff:what scaleTokens — 이름공간의 키 있는 값 토큰만 고르고 키 없는 토큰·재설정·하위 속성은 뺀다
package style

import (
	"fmt"
	"testing"
)

func TestScaleTokens(t *testing.T) {
	s := mustParse(t, "@theme {\n  --spacing: 0.25rem;\n  --spacing-*: initial;\n  --spacing-sm: 1rem;\n  --text-xl: 1.25rem;\n  --text-xl--line-height: 1.5;\n  --radius-md: 4px;\n}\n")
	cases := []struct {
		ns   string
		want string
	}{
		{"spacing", "[--spacing-sm]"},
		{"text", "[--text-xl]"},
		{"radius", "[--radius-md]"},
		{"color", "[]"},
	}
	for _, tc := range cases {
		var names []string
		for _, tk := range scaleTokens(s.Tokens, tc.ns) {
			names = append(names, tk.Name)
		}
		if got := fmt.Sprint(names); got != tc.want {
			t.Errorf("scaleTokens(%s) = %s, want %s", tc.ns, got, tc.want)
		}
	}
}
