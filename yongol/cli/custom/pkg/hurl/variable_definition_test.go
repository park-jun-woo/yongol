//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what variableDefinition — "이름=값"(공백 허용), 이름 없음·함수 이름(getEnv newDate newUuid)·"=" 없음·값 오류는 회복 불가
package hurl

import "testing"

func TestVariableDefinition(t *testing.T) {
	cases := []struct {
		in, name, want, err string
		idx                 int
	}{
		{"id=1", "id", `1:4 integer "1"`, "", 4},
		{"user_name = Bob Smith # c", "user_name", `1:13 string "Bob Smith"/1`, "", 21},
		{"=1", "", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'variable name'", 0},
		{"getEnv=1", "", `0:0  ""`, "1:1 fatal Parsing variable: conflicts with the getEnv function, use a different name", 6},
		{"newDate=1", "", `0:0  ""`, "1:1 fatal Parsing variable: conflicts with the newDate function, use a different name", 7},
		{"newUuid=1", "", `0:0  ""`, "1:1 fatal Parsing variable: conflicts with the newUuid function, use a different name", 7},
		{"x 1", "", `0:0  ""`, "1:3 fatal Parsing literal: expecting '='", 3},
		{"x=01", "x", `0:0  ""`, "1:5 fatal Parsing literal: expecting 'variable value'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		name, v, err := variableDefinition(r)
		if got, gotErr := g7ShowValue(v), describeError(err); name != c.name || got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("variableDefinition(%q) = %q, %s, %q, idx %d; want %q, %s, %q, idx %d", c.in, name, got, gotErr, r.idx, c.name, c.want, c.err, c.idx)
		}
	}
}
