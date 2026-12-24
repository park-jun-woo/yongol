//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what expr — newDate·newUuid는 함수, 그 밖의 이름(글자·숫자·_·-)은 변수, 이름이 없으면 회복 불가 "expecting a variable"
package hurl

import (
	"fmt"
	"testing"
)

func TestExpr(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"newDate}}", "newDate@1:1 fn=true", "", 7},
		{"newUuid", "newUuid@1:1 fn=true", "", 7},
		{"newDates", "newDates@1:1 fn=false", "", 8},
		{"a_b-1 }}", "a_b-1@1:1 fn=false", "", 5},
		{"é2.x", "é2@1:1 fn=false", "", 2},
		{" x", "@0:0 fn=false", "1:1 fatal Parsing template variable: expecting a variable", 0},
		{"", "@0:0 fn=false", "1:1 fatal Parsing template variable: expecting a variable", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		p, err := expr(r)
		got := fmt.Sprintf("%s@%d:%d fn=%t", p.Name, p.Line, p.Col, p.Function)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("expr(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
