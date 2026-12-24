//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what classStart — "[" "[^"는 그대로, 맨 앞 "]"는 글자로 건너뜀
package hurl

import "testing"

func TestClassStart(t *testing.T) {
	cases := []struct {
		pattern string
		want    int
	}{
		{"[a]", 0},
		{"[^a]", 0},
		{"[]a]", 1},
		{"[^]a]", 2},
		{"[", 0},
		{"[^", 0},
	}
	for _, c := range cases {
		if got := classStart(c.pattern, 0); got != c.want {
			t.Errorf("classStart(%q) = %d, want %d", c.pattern, got, c.want)
		}
	}
}
