//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what levenshteinStep — 편집 거리 열을 한 글자씩 갱신(일치·불일치, 빈 문자열, 두 번째 열)
package hurl

import (
	"slices"
	"testing"
)

func TestLevenshteinStep(t *testing.T) {
	cases := []struct {
		column []int
		s      string
		c      rune
		x      int
		want   []int
	}{
		{[]int{0, 1, 2, 3}, "abc", 'a', 1, []int{1, 0, 1, 2}},
		{[]int{0, 1, 2, 3}, "abc", 'z', 1, []int{1, 1, 2, 3}},
		{[]int{1, 0, 1, 2}, "abc", 'b', 2, []int{2, 1, 0, 1}},
		{[]int{0, 1, 2, 3}, "abc", 'c', 1, []int{1, 1, 2, 2}},
		{[]int{0}, "", 'a', 1, []int{1}},
		{[]int{3}, "", 'a', 4, []int{4}},
		{[]int{0, 1}, "é", 'é', 1, []int{1, 0}},
	}
	for _, c := range cases {
		got := slices.Clone(c.column)
		levenshteinStep(got, []rune(c.s), c.c, c.x)
		if !slices.Equal(got, c.want) {
			t.Errorf("levenshteinStep(%v, %q, %q, %d) = %v, want %v", c.column, c.s, c.c, c.x, got, c.want)
		}
	}
}
