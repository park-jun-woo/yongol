//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what isIdentStart — ASCII 글자와 _만 이름 첫 글자로 보는지(경계 문자 포함)
package postgres

import "testing"

func TestIsIdentStart(t *testing.T) {
	cases := []struct {
		c    byte
		want bool
	}{
		{'_', true},
		{'a', true},
		{'z', true},
		{'A', true},
		{'Z', true},
		{'0', false},
		{'"', false},
		{'@', false}, // 'A'-1
		{'[', false}, // 'Z'+1
		{'`', false}, // 'a'-1
		{'{', false}, // 'z'+1
		{0xEA, false},
	}
	for _, tc := range cases {
		if got := isIdentStart(tc.c); got != tc.want {
			t.Errorf("isIdentStart(%q) = %v, want %v", tc.c, got, tc.want)
		}
	}
}
