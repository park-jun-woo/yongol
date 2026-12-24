//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what base64Value — "base64,글;"(Text는 안쪽 공백 포함 원문), base64 없음은 회복 가능, "," 없음·";" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestBase64Value(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"base64,YW55; tail", "1:1 base64 \"YW55\"", 12},
		{"base64, YW55 IGNh= ;", "1:1 base64 \"YW55 IGNh=\"", 20},
		{"base64,YW55 ;", "1:1 base64 \"YW55 \"", 13},
		{"base64,;", "1:1 base64 \"\"", 8},
		{"x", "1:1 recoverable Parsing literal: expecting 'base64'", 0},
		{"base64;", "1:7 fatal Parsing literal: expecting ','", 7},
		{"base64,YW55", "1:12 fatal Parsing literal: expecting ';'", 11},
		{"base64,YQ==x;", "1:12 fatal Parsing literal: expecting ';'", 12},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := base64Value(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("base64Value(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
