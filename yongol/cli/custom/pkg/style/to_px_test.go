//ff:func feature=style type=test control=iteration dimension=1
//ff:what toPx — px·rem(16px)·0만 픽셀로 바꾸고 em 등 다른 단위와 길이 아닌 값은 거부한다
package style

import "testing"

func TestToPx(t *testing.T) {
	cases := []struct {
		in string
		px float64
		ok bool
	}{
		{"0", 0, true},
		{"12px", 12, true},
		{"1.5rem", 24, true},
		{"2em", 0, false},
		{"50%", 0, false},
		{"auto", 0, false},
	}
	for _, tc := range cases {
		if px, ok := toPx(tc.in); px != tc.px || ok != tc.ok {
			t.Errorf("toPx(%q) = %v, %v; want %v, %v", tc.in, px, ok, tc.px, tc.ok)
		}
	}
}
