//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isAlphanumeric — 유니코드 글자·숫자(ASCII, 한글, 아라비아 숫자, 로마 숫자, 분수)는 참, 기호·공백·제어 글자는 거짓
package hurl

import "testing"

func TestIsAlphanumeric(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'0', true},
		{'é', true},
		{'한', true},
		{'٣', true},
		{'Ⅻ', true},
		{'½', true},
		{'_', false},
		{'-', false},
		{' ', false},
		{'\n', false},
		{'{', false},
	}
	for _, c := range cases {
		if got := isAlphanumeric(c.c); got != c.want {
			t.Errorf("isAlphanumeric(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
