//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what capture — [Captures] 한 줄(이름·쿼리·필터·위치), 이름·":" 없으면 회복 가능, 쿼리·필터·줄 끝 오류
package hurl

import (
	"fmt"
	"testing"
)

func TestCapture(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"id: jsonpath \"$.id\" count\n", "1:1 id=jsonpath@1:5[string:$.id@1:14] {count@1:21()}", "", 26},
		{"\n x : status # c", "2:2 x=status@2:6[] {}", "", 16},
		{": status", "0:0 =@0:0[] {}", "1:1 recoverable Parsing literal: expecting 'key-string'", 0},
		{"id: foo", "0:0 =@0:0[] {}", "1:5 recoverable Parsing literal: expecting 'certificate'", 4},
		{"id: status nth 01", "0:0 =@0:0[] {}", "1:17 fatal Parsing literal: expecting 'natural'", 17},
		{"id: status ?", "0:0 =@0:0[] {}", "1:12 fatal Parsing literal: expecting 'line_terminator'", 12},
	}
	for _, c := range cases {
		r := testReader(c.in)
		cp, err := parseCapture(r)
		got := fmt.Sprintf("%d:%d %s=%s@%d:%d[%s] {%s}", cp.Line, cp.Col, cp.Name.String(), cp.Query.Type, cp.Query.Line, cp.Query.Col, g8Values(cp.Query.Args), g8Filters(cp.Filters))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("capture(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
