//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what unquotedTemplate — 줄 끝·#·탭 앞까지 읽고 뒤 공백은 빼고 커서를 마지막 글자 뒤에 둔다. 잘못된 이스케이프·닫히지 않은 {{는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestUnquotedTemplate(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"abc  # c", `1:1 ["abc"]`, "", 3},
		{"a b \nx", `1:1 ["a b"]`, "", 3},
		{"  x", `1:1 ["  x"]`, "", 3},
		{"   ", "1:1 []", "", 0},
		{"", "1:1 []", "", 0},
		{"a{{x}}\tb", `1:1 ["a" {{x@1:4}}]`, "", 6},
		{"\\#x #", `1:1 ["#x"]`, "", 3},
		{"é{{x}}", `1:1 ["é" {{x@1:5}}]`, "", 6},
		{"a\"`b", "1:1 [\"a\\\"`b\"]", "", 4},
		{"a\\q", "0:0 []", "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
		{"{{x  ", "1:1 []", "1:4 fatal Parsing literal: expecting '}}'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := unquotedTemplate(r)
		got := fmt.Sprintf("%d:%d %s", tpl.Line, tpl.Col, g3DescribeParts(tpl.Parts))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("unquotedTemplate(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
