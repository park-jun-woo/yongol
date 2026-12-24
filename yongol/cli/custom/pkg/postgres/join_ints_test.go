//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what joinInts — 정수 목록을 공백 없이 쉼표로 잇고, 빈 목록은 빈 문자열
package postgres

import "testing"

func TestJoinInts(t *testing.T) {
	cases := []struct {
		in   []int
		want string
	}{
		{nil, ""},
		{[]int{255}, "255"},
		{[]int{10, 2}, "10,2"},
		{[]int{-1, 0, 7}, "-1,0,7"},
	}
	for _, c := range cases {
		if got := joinInts(c.in); got != c.want {
			t.Errorf("joinInts(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
