//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filter — 필터 이름·위치·인자, 맞는 필터가 없으면 회복 가능 "expecting 'filter'", 인자 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestFilter(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"count", "count@1:1 []", "", 5},
		{`nth 2`, "nth@1:1 [integer:2@1:5]", "", 5},
		{`replace /a/ "b"`, "replace@1:1 [regex:a@1:9 string:b@1:13]", "", 15},
		{`decode "utf-8"`, "decode@1:1 [string:utf-8@1:8]", "", 14},
		{"foo", "@0:0 []", "1:1 recoverable Parsing literal: expecting 'filter'", 0},
		{"nth x", "@0:0 []", "1:1 recoverable Parsing literal: expecting 'filter'", 0},
		{`split 1`, "@0:0 []", "1:7 fatal Parsing literal: expecting '\"'", 6},
		{"nth", "@0:0 []", "1:4 fatal Parsing space: expecting a space", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		f, err := parseFilter(r)
		got := fmt.Sprintf("%s@%d:%d [%s]", f.Name, f.Line, f.Col, g8Values(f.Args))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("filter(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
