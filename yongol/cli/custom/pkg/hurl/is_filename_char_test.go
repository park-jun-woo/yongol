//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isFilenameChar — 파일 이름 글자 판정(# ; { } 공백 줄바꿈 \ 는 아니고 [ : 탭 다바이트 글자는 맞음)
package hurl

import "testing"

func TestIsFilenameChar(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'a', true},
		{'.', true},
		{'/', true},
		{'[', true},
		{':', true},
		{'\t', true},
		{'é', true},
		{'#', false},
		{';', false},
		{'{', false},
		{'}', false},
		{' ', false},
		{'\n', false},
		{'\\', false},
	}
	for _, c := range cases {
		if got := isFilenameChar(c.c); got != c.want {
			t.Errorf("isFilenameChar(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
