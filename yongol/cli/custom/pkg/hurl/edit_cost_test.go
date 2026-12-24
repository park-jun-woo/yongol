//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what editCost — 같은 글자는 0, 다른 글자(대소문자·다바이트 포함)는 1
package hurl

import "testing"

func TestEditCost(t *testing.T) {
	cases := []struct {
		x, y rune
		want int
	}{
		{'a', 'a', 0},
		{'é', 'é', 0},
		{'a', 'b', 1},
		{'A', 'a', 1},
		{'é', 'e', 1},
		{0, ' ', 1},
	}
	for _, c := range cases {
		if got := editCost(c.x, c.y); got != c.want {
			t.Errorf("editCost(%q, %q) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
}
