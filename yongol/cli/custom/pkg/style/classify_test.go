//ff:func feature=style type=test control=iteration dimension=1
//ff:what classify — 토큰 이름을 가장 긴 네임스페이스로 나눠 키·하위 속성·Reset을 구하는지 본다
package style

import (
	"fmt"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct{ name, want string }{
		{"--color-primary", "color primary  false"},
		{"--font-weight-bold", "font-weight bold  false"},
		{"--font-sans", "font sans  false"},
		{"--text-xl--line-height", "text xl line-height false"},
		{"--default-font-family--font-feature-settings", "default font-family font-feature-settings false"},
		{"--spacing", "spacing   false"},
		{"--inset-shadow-sm", "inset-shadow sm  false"},
		{"--text-shadow-lg", "text-shadow lg  false"},
		{"--color-*", "color *  true"},
		{"--*", "* *  true"},
		{"--brand-x", " brand-x  false"},
		{"--colorx", " colorx  false"},
		{"--brand--x", " brand x false"},
	}
	for _, tc := range cases {
		ns, key, sub, reset := classify(tc.name)
		if got := fmt.Sprintf("%s %s %s %t", ns, key, sub, reset); got != tc.want {
			t.Errorf("classify(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
