//ff:func feature=style type=test control=iteration dimension=1
//ff:what hexLinear — 3·4·6·8자리 hex를 선형 sRGB로 바꾸고 알파가 ff 미만이면(#rgba, 8자리) 거부한다
package style

import "testing"

func TestHexLinear(t *testing.T) {
	cases := []struct {
		in   string
		want [3]float64
		ok   bool
	}{
		{"#ffffff", [3]float64{1, 1, 1}, true},
		{"#000", [3]float64{0, 0, 0}, true},
		{"#ff0000", [3]float64{1, 0, 0}, true},
		{"#0f0f", [3]float64{0, 1, 0}, true},
		{"#0000ffff", [3]float64{0, 0, 1}, true},
		{"#808080", [3]float64{0.215861, 0.215861, 0.215861}, true},
		{"#fff8", [3]float64{}, false},
		{"#ffffff80", [3]float64{}, false},
	}
	for _, tc := range cases {
		got, ok := hexLinear(tc.in)
		if ok != tc.ok || !rcNear3(got, tc.want, 1e-6) {
			t.Errorf("hexLinear(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
