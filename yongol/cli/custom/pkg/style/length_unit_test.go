//ff:func feature=style type=test control=iteration dimension=1
//ff:what lengthUnit — 길이를 수와 단위로 나누고 "0"은 단위 없는 0, 길이가 아닌 값은 거부한다
package style

import "testing"

func TestLengthUnit(t *testing.T) {
	cases := []struct {
		in   string
		n    float64
		unit string
		ok   bool
	}{
		{"0", 0, "", true},
		{"40rem", 40, "rem", true},
		{"1.5PX", 1.5, "px", true},
		{"-.5em", -0.5, "em", true},
		{"0px", 0, "px", true},
		{"100%", 100, "%", true},
		{"10", 0, "", false},
		{"auto", 0, "", false},
		{"", 0, "", false},
	}
	for _, tc := range cases {
		n, unit, ok := lengthUnit(tc.in)
		if n != tc.n || unit != tc.unit || ok != tc.ok {
			t.Errorf("lengthUnit(%q) = %v, %q, %v; want %v, %q, %v", tc.in, n, unit, ok, tc.n, tc.unit, tc.ok)
		}
	}
}
