//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what splitWords — 공백(스페이스·탭·줄바꿈)으로 낱말을 나누고 base 기준 파일 오프셋을 붙인다
package postgres

import (
	"slices"
	"testing"
)

func TestSplitWords(t *testing.T) {
	cases := []struct {
		name string
		s    string
		base int
		want []word
	}{
		{"empty", "", 5, nil},
		{"only space", " \t\n ", 5, nil},
		{"one word no space", "abc", 7, []word{{"abc", 7}}},
		{"leading, inner and trailing space", " @rename  from=a\tto=b\n", 10, []word{{"@rename", 11}, {"from=a", 20}, {"to=b", 27}}},
		{"multi-byte text", "가 b", 0, []word{{"가", 0}, {"b", 4}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := splitWords(c.s, c.base); !slices.Equal(got, c.want) {
				t.Errorf("got %v want %v", got, c.want)
			}
		})
	}
}
