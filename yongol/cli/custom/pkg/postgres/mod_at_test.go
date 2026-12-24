//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what modAt — 범위 안이면 i번째 수정자, 범위 밖이면 0
package postgres

import "testing"

func TestModAt(t *testing.T) {
	cases := []struct {
		mods []int
		i    int
		want int
	}{
		{[]int{10, 2}, 0, 10},
		{[]int{10, 2}, 1, 2},
		{[]int{10}, 1, 0},
		{nil, 0, 0},
	}
	for _, c := range cases {
		if got := modAt(c.mods, c.i); got != c.want {
			t.Errorf("modAt(%v, %d) = %d, want %d", c.mods, c.i, got, c.want)
		}
	}
}
