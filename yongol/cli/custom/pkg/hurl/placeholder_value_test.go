//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what placeholderValue — {{식}}을 placeholder Value로(변수·함수, 식 위치), "{{" 없음은 회복 가능, 식·"}}" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestPlaceholderValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"{{ user_id }} tail", "1:1 placeholder user_id@1:4 false", 13},
		{"{{newUuid}}", "1:1 placeholder newUuid@1:3 true", 11},
		{"x", "1:1 recoverable Parsing literal: expecting '{{'", 0},
		{"{x}}", "1:1 recoverable Parsing literal: expecting '{{'", 0},
		{"{{ }}", "1:4 fatal Parsing template variable: expecting a variable", 3},
		{"{{x", "1:4 fatal Parsing literal: expecting '}}'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := placeholderValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %s@%d:%d %v", v.Line, v.Col, v.Kind, v.Placeholder.Name, v.Placeholder.Line, v.Placeholder.Col, v.Placeholder.Function)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("placeholderValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
