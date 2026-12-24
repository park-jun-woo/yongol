//ff:func feature=style type=test control=iteration dimension=1
//ff:what tokenValueProblem — 초기화 값, var()·theme() 참조, 네임스페이스 값 꼴마다 알맞은 문제를, 정상 값과 네임스페이스 밖은 ""를 돌려주는가
package style

import (
	"strings"
	"testing"
)

func TestTokenValueProblem(t *testing.T) {
	cases := []struct{ name, value, want string }{
		{"--brand", "var(--x)", ""},
		{"--color-*", "red", `namespace reset --color-* takes initial, not "red"`},
		{"--*", "none", "namespace reset --* takes initial"},
		{"--color-*", "INITIAL", ""},
		{"--*", "initial", ""},
		{"--color-a", "var(--color-b)", "--color-a refers to another variable"},
		{"--spacing-md", "Theme(spacing.4)", "refers to another variable"},
		{"--color-a", "red", `value "red" of --color-a is not a color (hex or a CSS color function)`},
		{"--color-a", "#FFF", ""},
		{"--radius-md", "4", "is not a length"},
		{"--text-xl--line-height", "1.5", ""},
		{"--text-xl--line-height", "tall", "is not a number, length or percentage"},
		{"--font-sans", "Inter, sans-serif", ""},
		{"--tab-size-2", "2.5", "is not a integer"},
	}
	for _, tc := range cases {
		ns, key, sub, reset := classify(tc.name)
		got := tokenValueProblem(Token{Name: tc.name, Namespace: ns, Key: key, Sub: sub, Reset: reset, Value: tc.value})
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("tokenValueProblem(%s: %s) = %q, want %q", tc.name, tc.value, got, tc.want)
		}
	}
}
