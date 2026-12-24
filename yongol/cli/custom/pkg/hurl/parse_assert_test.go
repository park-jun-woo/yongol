//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what assert — [Asserts] 한 줄(쿼리·필터·not·술어·값·위치), 쿼리 없으면 회복 가능, 필터·공백·술어·줄 끝 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestAssert(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"status == 200\n", "1:1 status@1:1[] {} 1:8 false == integer:200@1:11", "", 14},
		{"\n  jsonpath \"$.a\" count not exists # c\nx", "2:3 jsonpath@2:3[string:$.a@2:12] {count@2:18()} 2:24 true exists ", "", 39},
		{"foo == 1", "0:0 @0:0[] {} 0:0 false  ", "1:1 recoverable Parsing literal: expecting 'certificate'", 0},
		{"status nth 01 == 1", "0:0 @0:0[] {} 0:0 false  ", "1:13 fatal Parsing literal: expecting 'natural'", 13},
		{"status", "0:0 @0:0[] {} 0:0 false  ", "1:7 fatal Parsing space: expecting a space", 6},
		{"status foo", "0:0 @0:0[] {} 0:0 false  ", "1:8 fatal Parsing predicate: expecting a predicate", 7},
		{"status == 200 x", "0:0 @0:0[] {} 0:0 false  ", "1:15 fatal Parsing literal: expecting 'line_terminator'", 15},
	}
	for _, c := range cases {
		r := testReader(c.in)
		a, err := parseAssert(r)
		var vals []Value
		if a.Predicate.Value != nil {
			vals = append(vals, *a.Predicate.Value)
		}
		got := fmt.Sprintf("%d:%d %s@%d:%d[%s] {%s} %d:%d %t %s %s", a.Line, a.Col, a.Query.Type, a.Query.Line, a.Query.Col, g8Values(a.Query.Args), g8Filters(a.Filters), a.Predicate.Line, a.Predicate.Col, a.Predicate.Not, a.Predicate.Op, g8Values(vals))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("assert(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
