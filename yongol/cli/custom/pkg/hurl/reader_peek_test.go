//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.peek — 커서의 글자를 돌려주고 커서는 그대로, 끝이면 (0, false)
package hurl

import "testing"

func TestReaderPeek(t *testing.T) {
	cases := []struct {
		text   string
		idx    int
		wantC  rune
		wantOK bool
	}{
		{"ab", 0, 'a', true},
		{"ab", 1, 'b', true},
		{"ab", 2, 0, false},
		{"", 0, 0, false},
		{"é日", 1, '日', true},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		gotC, gotOK := r.peek()
		if gotC != c.wantC || gotOK != c.wantOK || r.idx != c.idx {
			t.Errorf("peek(%q at %d) = %q, %v, idx %d; want %q, %v, idx %d", c.text, c.idx, gotC, gotOK, r.idx, c.wantC, c.wantOK, c.idx)
		}
	}
}
