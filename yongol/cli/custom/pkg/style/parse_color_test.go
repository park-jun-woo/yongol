//ff:func feature=style type=test control=iteration dimension=1
//ff:what parseColor — hex·rgb·hsl·oklch를 대소문자 없이 갈래로 보내 흰/검을 내고, 반투명·lab()·color()·이름 색은 계산하지 않는다
package style

import "testing"

func TestParseColor(t *testing.T) {
	white, black := [3]float64{1, 1, 1}, [3]float64{}
	cases := []struct {
		in   string
		want [3]float64
		ok   bool
	}{
		{"#FFFFFF", white, true},
		{"#000", black, true},
		{"RGB(255, 255, 255)", white, true},
		{"rgba(0 0 0 / 100%)", black, true},
		{"hsl(0 0% 100%)", white, true},
		{"HSLA(0, 0%, 0%, 1)", black, true},
		{"oklch(1 0 0)", white, true},
		{"OKLCH(0 0 0)", black, true},
		{"#ffff", white, true},
		{"#fff8", black, false},
		{"#FFFFFF80", black, false},
		{"rgb(0 0 0 / 50%)", black, false},
		{"hsl(0 0% 100% / 0.5)", black, false},
		{"oklch(1 0 0 / 0.1)", black, false},
		{"lab(50% 0 0)", black, false},
		{"color(srgb 1 1 1)", black, false},
		{"oklab(1 0 0)", black, false},
		{"white", black, false},
		{"transparent", black, false},
	}
	for _, tc := range cases {
		got, ok := parseColor(tc.in)
		if ok != tc.ok || (ok && !rcNear3(got, tc.want, 1e-6)) {
			t.Errorf("parseColor(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
