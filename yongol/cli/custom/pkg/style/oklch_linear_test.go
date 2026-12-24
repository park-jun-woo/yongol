//ff:func feature=style type=test control=iteration dimension=1
//ff:what oklchLinear — oklch(1 0 0)=흰, oklch(0 0 0)=검, Tailwind 빨강(#ff0000)과 퍼센트 꼴을 선형 sRGB로 바꾸고 반투명은 거부한다
package style

import "testing"

func TestOklchLinear(t *testing.T) {
	cases := []struct {
		in   string
		want [3]float64
		tol  float64
		ok   bool
	}{
		{"oklch(1 0 0)", [3]float64{1, 1, 1}, 1e-6, true},
		{"oklch(100% 0 0deg)", [3]float64{1, 1, 1}, 1e-6, true},
		{"oklch(0 0 0)", [3]float64{0, 0, 0}, 1e-9, true},
		{"oklch(0.627955 0.257683 29.2339)", [3]float64{1, 0, 0}, 1e-3, true},
		{"oklch(62.7955% 64.42% 29.2339)", [3]float64{1, 0, 0}, 1e-3, true},
		{"oklch(0.5 0 0 / 50%)", [3]float64{}, 0, false},
		{"oklch(0.5 0)", [3]float64{}, 0, false},
	}
	for _, tc := range cases {
		got, ok := oklchLinear(tc.in)
		if ok != tc.ok || (ok && !rcNear3(got, tc.want, tc.tol)) {
			t.Errorf("oklchLinear(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
