//ff:func feature=style type=test control=iteration dimension=1
//ff:what hslLinear — hsl(0 0% 100%)=흰, 0%=검, 원색 세 가지, 음수·360 넘는 색상각을 CSS Color 4 공식으로 바꾸고 반투명은 거부한다
package style

import "testing"

func TestHslLinear(t *testing.T) {
	cases := []struct {
		in   string
		want [3]float64
		ok   bool
	}{
		{"hsl(0 0% 100%)", [3]float64{1, 1, 1}, true},
		{"hsl(0 0% 0%)", [3]float64{0, 0, 0}, true},
		{"hsl(0 100% 50%)", [3]float64{1, 0, 0}, true},
		{"hsl(120deg 100% 50%)", [3]float64{0, 1, 0}, true},
		{"hsl(-120 100% 50%)", [3]float64{0, 0, 1}, true},
		{"hsla(480, 100%, 50%, 1)", [3]float64{0, 1, 0}, true},
		{"hsl(0 0% 50%)", [3]float64{0.214041, 0.214041, 0.214041}, true},
		{"hsla(0, 0%, 100%, 0.5)", [3]float64{}, false},
		{"hsl(0 x 50%)", [3]float64{}, false},
	}
	for _, tc := range cases {
		got, ok := hslLinear(tc.in)
		if ok != tc.ok || (ok && !rcNear3(got, tc.want, 1e-6)) {
			t.Errorf("hslLinear(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
