//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what query — 쿼리 종류·위치·인자(header, cookie 경로, regex, certificate), 없는 쿼리는 회복 가능, 인자 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestQuery(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"status", "status@1:1 []", "", 6},
		{"bodyx", "body@1:1 []", "", 4},
		{`header "X-Id"`, "header@1:1 [string:X-Id@1:8]", "", 13},
		{`cookie "sid[Max-Age]"`, "cookie@1:1 [string:sid@1:9 string:Max-Age@1:13]", "", 21},
		{`jsonpath "$.a"`, "jsonpath@1:1 [string:$.a@1:10]", "", 14},
		{`regex /a+/`, "regex@1:1 [regex:a+@1:7]", "", 10},
		{`certificate "Subject"`, "certificate@1:1 [string:Subject@1:13]", "", 21},
		{"foo", "@0:0 []", "1:1 recoverable Parsing literal: expecting 'certificate'", 0},
		{`header"X"`, "@0:0 []", "1:7 fatal Parsing space: expecting a space", 6},
		{"header 1", "@0:0 []", "1:8 fatal Parsing literal: expecting '\"'", 7},
	}
	for _, c := range cases {
		r := testReader(c.in)
		q, err := parseQuery(r)
		got := fmt.Sprintf("%s@%d:%d [%s]", q.Type, q.Line, q.Col, g8Values(q.Args))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("query(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
