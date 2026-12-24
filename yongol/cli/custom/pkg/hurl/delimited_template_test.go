//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what delimitedTemplate — 구분자 사이 템플릿. 여는 구분자 없음은 회복 가능, 잘못된 이스케이프·닫는 구분자 없음·닫히지 않은 {{는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestDelimitedTemplate(t *testing.T) {
	cases := []struct {
		in, delim, except, want, err string
		idx                          int
	}{
		{"\"a{{x}}\"", "\"", "\"", `1:1 ["a" {{x@1:5}}]`, "", 8},
		{"`a\"b`", "`", "`\n", `1:1 ["a\"b"]`, "", 5},
		{"a\"", "\"", "\"", "0:0 []", "1:1 recoverable Parsing literal: expecting '\"'", 0},
		{"\"\\q\"", "\"", "\"", "0:0 []", "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
		{"\"abc", "\"", "\"", "0:0 []", "1:5 fatal Parsing literal: expecting '\"'", 4},
		{"\"{{a\"", "\"", "\"", "1:1 []", "1:5 fatal Parsing literal: expecting '}}'", 5},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := delimitedTemplate(r, c.delim, c.except)
		got := fmt.Sprintf("%d:%d %s", tpl.Line, tpl.Col, g3DescribeParts(tpl.Parts))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("delimitedTemplate(%q, %q, %q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, c.delim, c.except, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
