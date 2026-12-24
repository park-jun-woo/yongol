//ff:func feature=style type=test control=iteration dimension=1
//ff:what linearize — 0.04045 이하는 12.92로 나누고 그 위는 2.4 감마 곡선으로 선형화한다
package style

import (
	"math"
	"testing"
)

func TestLinearize(t *testing.T) {
	cases := []struct {
		v, want float64
	}{
		{0, 0},
		{0.04045, 0.04045 / 12.92},
		{0.5, 0.214041},
		{1, 1},
	}
	for _, tc := range cases {
		if got := linearize(tc.v); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("linearize(%v) = %v, want %v", tc.v, got, tc.want)
		}
	}
}
