//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.readFrom — rune 색인 start부터 커서 앞까지의 글(빈 구간, 다바이트 글자), 커서는 그대로
package hurl

import "testing"

func TestReaderReadFrom(t *testing.T) {
	cases := []struct {
		text  string
		start int
		idx   int
		want  string
	}{
		{"abcd", 1, 3, "bc"},
		{"abcd", 2, 2, ""},
		{"ab", 0, 2, "ab"},
		{"é日x", 0, 2, "é日"},
		{"", 0, 0, ""},
	}
	for _, c := range cases {
		r := testReader(c.text)
		r.idx = c.idx
		if got := r.readFrom(c.start); got != c.want || r.idx != c.idx {
			t.Errorf("readFrom(%q, %d..%d) = %q, idx %d; want %q", c.text, c.start, c.idx, got, r.idx, c.want)
		}
	}
}
