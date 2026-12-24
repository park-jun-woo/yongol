//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.peekN — 커서부터 n글자(rune)를 돌려주고 끝에서 잘림, 커서는 그대로
package hurl

import "testing"

func TestReaderPeekN(t *testing.T) {
	cases := []struct {
		text string
		idx  int
		n    int
		want string
	}{
		{"abc", 0, 2, "ab"},
		{"abc", 1, 5, "bc"},
		{"abc", 3, 2, ""},
		{"abc", 0, 0, ""},
		{"", 0, 2, ""},
		{"é日x", 0, 2, "é日"},
		{"\r\n", 0, 2, "\r\n"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		if got := r.peekN(c.n); got != c.want || r.idx != c.idx {
			t.Errorf("peekN(%q at %d, %d) = %q, idx %d; want %q, idx %d", c.text, c.idx, c.n, got, r.idx, c.want, c.idx)
		}
	}
}
