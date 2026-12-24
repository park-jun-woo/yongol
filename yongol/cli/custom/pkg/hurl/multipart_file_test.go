//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multipartFile — "file,이름;"과 선택적 내용 형식(줄 끝이면 없음), "file," 없으면 회복 가능, 이름·";"·형식 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestMultipartFile(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"file,a.txt;", "a.txt@1:6|", "", 11},
		{"file, a.txt ;\n", "a.txt@1:7|", "", 13},
		{"file,a.txt;  # c", "a.txt@1:6|", "", 11},
		{"file,{{dir}}/a.txt; text/plain", "{{dir}}/a.txt@1:6|text/plain", "", 30},
		{"x", "@0:0|", "1:1 recoverable Parsing literal: expecting 'file,'", 0},
		{"file,;", "@0:0|", "1:6 fatal Parsing filename: expecting a filename", 5},
		{"file,a.txt", "@0:0|", "1:11 fatal Parsing literal: expecting ';'", 10},
		{"file,a.txt; ?", "a.txt@1:6|", "1:13 fatal Parsing file content type: expecting a content type", 12},
	}
	for _, c := range cases {
		r := testReader(c.in)
		name, ct, err := multipartFile(r)
		got := fmt.Sprintf("%s@%d:%d|%s", name.String(), name.Line, name.Col, ct)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("multipartFile(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
