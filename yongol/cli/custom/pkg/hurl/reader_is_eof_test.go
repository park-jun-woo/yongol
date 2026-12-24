//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.isEOF — 커서가 rune 개수와 같을 때만 참(빈 글, 중간, 다바이트 글자 뒤)
package hurl

import "testing"

func TestReaderIsEOF(t *testing.T) {
	cases := []struct {
		text string
		idx  int
		want bool
	}{
		{"", 0, true},
		{"ab", 0, false},
		{"ab", 1, false},
		{"ab", 2, true},
		{"é", 1, true},
		{"日本", 1, false},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		if got := r.isEOF(); got != c.want {
			t.Errorf("isEOF(%q at %d) = %v; want %v", c.text, c.idx, got, c.want)
		}
	}
}
