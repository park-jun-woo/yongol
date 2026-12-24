//ff:func feature=style type=test control=iteration dimension=1
//ff:what sizeRank — 크기 이름의 순서, "base"는 "md"와 같고 크기 이름이 아니면 -1
package style

import "testing"

func TestSizeRank(t *testing.T) {
	cases := []struct {
		key  string
		want int
	}{
		{"3xs", 0},
		{"sm", 3},
		{"md", 4},
		{"base", 4},
		{"lg", 5},
		{"9xl", 14},
		{"huge", -1},
		{"", -1},
	}
	for _, tc := range cases {
		if got := sizeRank(tc.key); got != tc.want {
			t.Errorf("sizeRank(%q) = %d, want %d", tc.key, got, tc.want)
		}
	}
}
