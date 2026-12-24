//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.peekIf — 커서부터 조건에 맞는 첫 글자를 찾고(커서 앞은 보지 않음) 커서는 그대로, 없으면 (0, false)
package hurl

import (
	"testing"
	"unicode"
)

func TestReaderPeekIf(t *testing.T) {
	cases := []struct {
		text   string
		idx    int
		pred   func(rune) bool
		wantC  rune
		wantOK bool
	}{
		{"ab c", 0, isSpace, ' ', true},
		{" ab", 0, isSpace, ' ', true},
		{"abc", 0, isSpace, 0, false},
		{"a bc", 2, isSpace, 0, false},
		{"", 0, isSpace, 0, false},
		{"x1y2", 0, unicode.IsDigit, '1', true},
		{"x1y2", 2, unicode.IsDigit, '2', true},
		{"aé日", 1, unicode.IsLetter, 'é', true},
		{"é日", 0, func(c rune) bool { return c > 0x3000 }, '日', true},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		gotC, gotOK := r.peekIf(c.pred)
		if gotC != c.wantC || gotOK != c.wantOK || r.idx != c.idx {
			t.Errorf("peekIf(%q at %d) = %q, %v, idx %d; want %q, %v, idx %d", c.text, c.idx, gotC, gotOK, r.idx, c.wantC, c.wantOK, c.idx)
		}
	}
}
