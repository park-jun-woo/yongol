//ff:func feature=style type=test control=iteration dimension=1
//ff:what rgbLinear — rgb()/rgba()의 0-255·퍼센트·쉼표·빗금 알파 꼴을 선형 sRGB로 바꾸고 범위 밖은 자르며 반투명은 거부한다
package style

import "testing"

func TestRgbLinear(t *testing.T) {
	cases := []struct {
		in   string
		want [3]float64
		ok   bool
	}{
		{"rgb(255 255 255)", [3]float64{1, 1, 1}, true},
		{"rgb(100%, 0%, 0%)", [3]float64{1, 0, 0}, true},
		{"rgba(0, 255, 0, 1)", [3]float64{0, 1, 0}, true},
		{"rgb(0 0 255 / 100%)", [3]float64{0, 0, 1}, true},
		{"rgb(128 128 128)", [3]float64{0.215861, 0.215861, 0.215861}, true},
		{"rgb(300 -5 0)", [3]float64{1, 0, 0}, true},
		{"rgba(0 0 0 / 0.5)", [3]float64{}, false},
		{"rgb(0 0)", [3]float64{}, false},
	}
	for _, tc := range cases {
		got, ok := rgbLinear(tc.in)
		if ok != tc.ok || (ok && !rcNear3(got, tc.want, 1e-6)) {
			t.Errorf("rgbLinear(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
