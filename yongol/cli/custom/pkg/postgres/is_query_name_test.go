//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isQueryName — 글자·_로 시작해 글자·숫자·_만 이어지는 Go 식별자만 받는지(빈 이름 거절)
package postgres

import "testing"

func TestIsQueryName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"GetUser", true},
		{"_x1", true},
		{"사용자조회", true},
		{"a1_2", true},
		{"", false},
		{"1a", false},
		{"get-user", false},
		{"a.b", false},
	}
	for _, tc := range cases {
		if got := isQueryName(tc.name); got != tc.want {
			t.Errorf("isQueryName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
