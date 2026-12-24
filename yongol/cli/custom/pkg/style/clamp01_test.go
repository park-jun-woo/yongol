//ff:func feature=style type=test control=iteration dimension=1
//ff:what clamp01 — 값을 [0, 1]로 자른다
package style

import "testing"

func TestClamp01(t *testing.T) {
	cases := []struct {
		v, want float64
	}{
		{-1, 0},
		{0, 0},
		{0.3, 0.3},
		{1, 1},
		{2, 1},
	}
	for _, tc := range cases {
		if got := clamp01(tc.v); got != tc.want {
			t.Errorf("clamp01(%v) = %v, want %v", tc.v, got, tc.want)
		}
	}
}
