//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what option — [Options] 한 줄(앞 빈 줄·주석 건너뜀, variable, 각 값 파서), ":" 없음은 회복 가능, 모르는 이름·값 오류·줄 끝 아님은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"\n# c\n  insecure: true\nGET", `3:3 insecure "" 3:13 bool "true"`, "", 22},
		{"cacert : a.pem # c", `1:1 cacert "" 1:10 string "a.pem"/1`, "", 18},
		{"variable: id=1", `1:1 variable "id" 1:14 integer "1"`, "", 14},
		{"max-redirs: -1", `1:1 max-redirs "" 1:13 integer "-1"`, "", 14},
		{"foo", `0:0  "" 0:0  ""`, "1:4 recoverable Parsing literal: expecting ':'", 3},
		{"[Asserts]", `0:0  "" 0:0  ""`, "1:1 recoverable Parsing literal: expecting ':'", 0},
		{"max_redirs: 1", `0:0  "" 0:0  ""`, "1:1 fatal Parsing option: the option name is not valid. Did you mean max-redirs?", 12},
		{"variable: getEnv=1", `0:0  "" 0:0  ""`, "1:11 fatal Parsing variable: conflicts with the getEnv function, use a different name", 16},
		{"insecure: yes", `0:0  "" 0:0  ""`, "1:11 fatal Parsing literal: expecting 'true|false'", 10},
		{"delay: 1s x", `0:0  "" 0:0  ""`, "1:11 fatal Parsing literal: expecting 'line_terminator'", 11},
	}
	for _, c := range cases {
		r := testReader(c.in)
		o, err := parseOption(r)
		got := fmt.Sprintf("%d:%d %s %q %s", o.Line, o.Col, o.Name, o.Variable, g7ShowValue(o.Value))
		if gotErr := describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("option(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
