//ff:func feature=style type=test control=iteration dimension=1
//ff:what valueKind — 하위 속성의 꼴, 모르는 하위 속성은 아무 값, 네임스페이스의 꼴, 꼴이 없는 네임스페이스는 아무 값인가
package style

import "testing"

func TestValueKind(t *testing.T) {
	cases := []struct{ name, want string }{
		{"--text-xl--line-height", kindLeading},
		{"--text-xl--letter-spacing", kindLength},
		{"--text-xl--font-weight", kindNumber},
		{"--font-sans--font-feature-settings", kindAny},
		{"--color-a", kindColor},
		{"--aspect-video", kindRatio},
		{"--zoom-lg", kindZoom},
		{"--font-sans", kindAny},
		{"--brand", kindAny},
	}
	for _, tc := range cases {
		ns, key, sub, reset := classify(tc.name)
		if got := valueKind(Token{Name: tc.name, Namespace: ns, Key: key, Sub: sub, Reset: reset}); got != tc.want {
			t.Errorf("valueKind(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
