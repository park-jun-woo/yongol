//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what fileContentType — 내용 형식(글자·숫자·/;=-, 사이 공백 유지, 뒤 공백 안 읽음), 없으면 회복 불가
package hurl

import "testing"

func TestFileContentType(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"text/plain", "text/plain", "", 10},
		{"text/plain; charset=utf-8  # c", "text/plain; charset=utf-8", "", 25},
		{"application/vnd-x  \n", "application/vnd-x", "", 17},
		{"é/ü1", "é/ü1", "", 4},
		{"#x", "", "1:1 fatal Parsing file content type: expecting a content type", 0},
		{"", "", "1:1 fatal Parsing file content type: expecting a content type", 0},
		{"   ", "", "1:1 fatal Parsing file content type: expecting a content type", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := fileContentType(r)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("fileContentType(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
