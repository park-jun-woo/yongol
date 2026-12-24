//ff:func feature=style type=test control=iteration dimension=1
//ff:what contrast — WCAG 대비가 흰/검 21:1과 nisabit DESIGN-TOKENS.md 표의 수치(소수 둘째 자리)에 맞고 순서에 무관하다
package style

import (
	"fmt"
	"testing"
)

func TestContrast(t *testing.T) {
	cases := []struct {
		fg, bg string
		want   string
	}{
		{"#FFFFFF", "#000000", "21.00"},
		{"#FFFFFF", "#FFFFFF", "1.00"},
		{"#FFFFFF", "#3B82F6", "3.68"},
		{"#1C1B17", "#FDB801", "9.88"},
		{"#1C1B17", "#FFFFFF", "17.23"},
		{"#1C1B17", "#EBAA00", "8.44"},
		{"#888477", "#F7F6F3", "3.46"},
		{"#7A5900", "#FDB801", "3.70"},
		{"#FFFFFF", "#B42318", "6.57"},
		{"#5F5C53", "#FDECEA", "5.84"},
	}
	for _, tc := range cases {
		f, b := rcLinear(t, tc.fg), rcLinear(t, tc.bg)
		got, rev := fmt.Sprintf("%.2f", contrast(f, b)), fmt.Sprintf("%.2f", contrast(b, f))
		if got != tc.want || rev != tc.want {
			t.Errorf("contrast(%s, %s) = %s (reversed %s), want %s", tc.fg, tc.bg, got, rev, tc.want)
		}
	}
}
