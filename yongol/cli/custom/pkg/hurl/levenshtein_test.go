//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what levenshtein — 편집 거리(빈 문자열, 같은 문자열, 삽입·삭제·치환, 다바이트 문자)
package hurl

import "testing"

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3},
		{"Asserts", "Asserts", 0},
		{"Captures", "Capture", 1},
		{"é", "e", 1},
	}
	for _, c := range cases {
		if got := levenshtein(c.a, c.b); got != c.want {
			t.Errorf("levenshtein(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
