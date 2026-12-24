//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what placeholder — "{{ 식 }}"(공백·탭 허용, 함수), "{{" 없음은 회복 가능, 빈 식·"}}" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestPlaceholder(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"{{ x }}!", "x@1:4 fn=false", "", 7},
		{"{{newUuid}}", "newUuid@1:3 fn=true", "", 11},
		{"{{\tx\t}}", "x@1:4 fn=false", "", 7},
		{"{x}}", "@0:0 fn=false", "1:1 recoverable Parsing literal: expecting '{{'", 0},
		{"{{ }}", "@0:0 fn=false", "1:4 fatal Parsing template variable: expecting a variable", 3},
		{"{{x", "@0:0 fn=false", "1:4 fatal Parsing literal: expecting '}}'", 3},
		{"{{x }", "@0:0 fn=false", "1:5 fatal Parsing literal: expecting '}}'", 5},
	}
	for _, c := range cases {
		r := testReader(c.in)
		p, err := parsePlaceholder(r)
		got := fmt.Sprintf("%s@%d:%d fn=%t", p.Name, p.Line, p.Col, p.Function)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("placeholder(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
