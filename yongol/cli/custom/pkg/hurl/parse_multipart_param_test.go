//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multipartParam — 파일 항목 먼저, 회복 가능하게 실패하면 "이름: 값"으로 다시, 회복 불가 오류·둘 다 아닌 줄
package hurl

import (
	"fmt"
	"testing"
)

func TestMultipartParam(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"f: file,a.txt;\n", "1:1 f file=a.txt value=<nil> ct=", "", 15},
		{"  \n f: hello # c\nx", "2:2 f file=<nil> value=hello ct=", "", 17},
		{"f: file,;", "0:0  file=<nil> value=<nil> ct=", "1:9 fatal Parsing filename: expecting a filename", 8},
		{": x", "0:0  file=<nil> value=<nil> ct=", "1:1 recoverable Parsing literal: expecting 'key-string'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		p, err := parseMultipartParam(r)
		got := fmt.Sprintf("%d:%d %s file=%v value=%v ct=%s", p.Line, p.Col, p.Name.String(), p.File, p.Value, p.ContentType)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("multipartParam(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
