//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what fileParam — multipart "이름: file,경로; 형식" 한 줄(위치·이름·파일·형식), 키·"file," 없으면 회복 가능, 줄 끝 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestFileParam(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"file1: file,a.txt; text/plain\n", "1:1 file1 file=a.txt value=<nil> ct=text/plain", "", 30},
		{"\n  f:file,b.bin;", "2:3 f file=b.bin value=<nil> ct=", "", 16},
		{"f file,a", "0:0  file=<nil> value=<nil> ct=", "1:3 recoverable Parsing literal: expecting ':'", 3},
		{"f: x", "0:0  file=<nil> value=<nil> ct=", "1:4 recoverable Parsing literal: expecting 'file,'", 3},
		{"f: file,a.txt; text/plain ?", "0:0  file=<nil> value=<nil> ct=", "1:27 fatal Parsing literal: expecting 'line_terminator'", 27},
	}
	for _, c := range cases {
		r := testReader(c.in)
		p, err := fileParam(r)
		got := fmt.Sprintf("%d:%d %s file=%v value=%v ct=%s", p.Line, p.Col, p.Name.String(), p.File, p.Value, p.ContentType)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("fileParam(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
