//ff:func feature=style type=test control=iteration dimension=1
//ff:what isColor — hex·CSS 색 함수·transparent·currentcolor만 색이고 색 이름·잘못된 hex는 아닌가
package style

import "testing"

func TestIsColor(t *testing.T) {
	cases := []struct {
		v    string
		want bool
	}{
		{"#fff", true},
		{"#ffff", true},
		{"#ffffff", true},
		{"#ffffff80", true},
		{"#fffff", false},
		{"#ggg", false},
		{"oklch(0.45 0.16 264)", true},
		{"rgb(0 0 0 / 50%)", true},
		{"hsl(0 72% 42%)", true},
		{"color(display-p3 1 0 0)", true},
		{"rgb(calc(1) 0 0)", false},
		{"transparent", true},
		{"currentcolor", true},
		{"red", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isColor(tc.v); got != tc.want {
			t.Errorf("isColor(%q) = %v, want %v", tc.v, got, tc.want)
		}
	}
}
