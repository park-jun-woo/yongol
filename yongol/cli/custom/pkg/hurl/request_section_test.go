//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what requestSection — 요청 구역 이름(긴·짧은 철자)과 종류, 응답 구역 이름·틀린 이름은 요청 구역 이름 오류(Did you mean 포함)
package hurl

import (
	"fmt"
	"testing"
)

func TestRequestSection(t *testing.T) {
	cases := []struct {
		text string
		want string // name kind pos params|error
	}{
		{"[QueryStringParams]\na: b\n", "QueryStringParams query 1:1 1|"},
		{"[Form]\nx: 1\ny: 2\n", "Form form 1:1 2|"},
		{"\n[BasicAuth]\nu: p\n", "BasicAuth basicauth 2:1 1|"},
		{"[Captures]\n", "  0:0 0|1:2 fatal Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options"},
		{"[Optons]\n", "  0:0 0|1:2 fatal Parsing request section name: the section is not valid. Did you mean Options?"},
		{"[]", "  0:0 0|1:1 recoverable Parsing literal: expecting 'a valid section name'"},
	}
	for _, c := range cases {
		s, err := requestSection(testReader(c.text))
		got := fmt.Sprintf("%s %s %d:%d %d|%s", s.Name, s.Kind, s.Line, s.Col, len(s.Params), describeError(err))
		if got != c.want {
			t.Errorf("requestSection(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
