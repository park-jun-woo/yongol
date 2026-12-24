//ff:func feature=style type=test control=iteration dimension=1
//ff:what luminance — 선형 sRGB의 WCAG 상대 휘도 가중치(0.2126, 0.7152, 0.0722)
package style

import (
	"math"
	"testing"
)

func TestLuminance(t *testing.T) {
	cases := []struct {
		c    [3]float64
		want float64
	}{
		{[3]float64{1, 1, 1}, 1},
		{[3]float64{0, 0, 0}, 0},
		{[3]float64{1, 0, 0}, 0.2126},
		{[3]float64{0, 1, 0}, 0.7152},
		{[3]float64{0, 0, 1}, 0.0722},
	}
	for _, tc := range cases {
		if got := luminance(tc.c); math.Abs(got-tc.want) > 1e-12 {
			t.Errorf("luminance(%v) = %v, want %v", tc.c, got, tc.want)
		}
	}
}
