//ff:func feature=style type=test control=iteration dimension=1
//ff:what charDelta — [ ( 는 +1, ] ) 는 -1, 나머지 바이트는 0인지 본다
package style

import "testing"

func TestCharDelta(t *testing.T) {
	cases := []struct {
		c    byte
		want int
	}{
		{'[', 1}, {'(', 1}, {']', -1}, {')', -1}, {'{', 0}, {':', 0}, {'a', 0},
	}
	for _, tc := range cases {
		if got := charDelta(tc.c); got != tc.want {
			t.Errorf("charDelta(%q) = %d, want %d", tc.c, got, tc.want)
		}
	}
}
