//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.read — 커서의 글자를 돌려주고 한 칸 옮김, 끝이면 (0, false)에 커서 그대로
package hurl

import "testing"

func TestReaderRead(t *testing.T) {
	cases := []struct {
		text    string
		idx     int
		wantC   rune
		wantOK  bool
		wantIdx int
	}{
		{"ab", 0, 'a', true, 1},
		{"ab", 1, 'b', true, 2},
		{"ab", 2, 0, false, 2},
		{"", 0, 0, false, 0},
		{"é日", 1, '日', true, 2},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		gotC, gotOK := r.read()
		if gotC != c.wantC || gotOK != c.wantOK || r.idx != c.wantIdx {
			t.Errorf("read(%q at %d) = %q, %v, idx %d; want %q, %v, idx %d", c.text, c.idx, gotC, gotOK, r.idx, c.wantC, c.wantOK, c.wantIdx)
		}
	}
}
