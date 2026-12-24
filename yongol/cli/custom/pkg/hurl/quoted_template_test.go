//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what quotedTemplate — "..." 템플릿(\" 이스케이프, ` # 허용, 자리표시자). 여는 " 없음은 회복 가능, 줄바꿈 앞에서 닫는 " 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestQuotedTemplate(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"\"a\\\"b\" x", `1:1 ["a\"b"]`, "", 6},
		{"\"a`{{x}}\"", "1:1 [\"a`\" {{x@1:6}}]", "", 9},
		{"\"a#b\"", `1:1 ["a#b"]`, "", 5},
		{"\"\"", "1:1 []", "", 2},
		{"x\"", "0:0 []", "1:1 recoverable Parsing literal: expecting '\"'", 0},
		{"\"a\nb\"", "0:0 []", "1:3 fatal Parsing literal: expecting '\"'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := quotedTemplate(r)
		got := fmt.Sprintf("%d:%d %s", tpl.Line, tpl.Col, g3DescribeParts(tpl.Parts))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("quotedTemplate(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
