//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.readWhile — 조건이 맞는 동안 읽어 그 글을 돌려주고 커서를 옮김(곧바로 불일치, 글 끝에서 멈춤)
package hurl

import (
	"testing"
	"unicode"
)

func TestReaderReadWhile(t *testing.T) {
	cases := []struct {
		text    string
		idx     int
		pred    func(rune) bool
		want    string
		wantIdx int
	}{
		{"  x", 0, isSpace, "  ", 2},
		{"x  ", 0, isSpace, "", 0},
		{"ab12c", 2, unicode.IsDigit, "12", 4},
		{"123", 0, unicode.IsDigit, "123", 3},
		{"", 0, isSpace, "", 0},
		{"é日 x", 0, unicode.IsLetter, "é日", 2},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		if got := r.readWhile(c.pred); got != c.want || r.idx != c.wantIdx {
			t.Errorf("readWhile(%q at %d) = %q, idx %d; want %q, idx %d", c.text, c.idx, got, r.idx, c.want, c.wantIdx)
		}
	}
}
