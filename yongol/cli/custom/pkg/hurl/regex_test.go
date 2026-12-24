//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what regex — /패턴/ 읽기(\/ 은 /, 다른 이스케이프 유지), 여는 / 없음은 회복 가능, 끝 없음·컴파일 실패는 회복 불가(Go 오류 원문은 basis)
package hurl

import (
	"fmt"
	"testing"
)

func TestRegex(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"x/a/", "1:1 recoverable Parsing literal: expecting '/'", 0},
		{"/a+/ tail", "1:1 regex \"a+\"", 4},
		{`/a\/b/`, "1:1 regex \"a/b\"", 6},
		{`/\d+\.x/`, "1:1 regex \"\\\\d+\\\\.x\"", 8},
		{"/é/", "1:1 regex \"é\"", 3},
		{"//", "1:1 regex \"\"", 2},
		{"/abc", "1:5 fatal Parsing regex: invalid Regex expression: unexpected end of file", 4},
		{`/a\`, "1:4 fatal Parsing regex: invalid Regex expression: unexpected end of file", 3},
		{"/a(/", "1:2 fatal Parsing regex: invalid Regex expression: unclosed group", 4},
		{"/x{a}/", "1:2 fatal Parsing regex: invalid Regex expression: repetition quantifier expects a valid decimal", 6},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := regex(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("regex(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
	for in, want := range map[string]string{"/a(/": "error parsing regexp: missing closing ): `a(`", "/x{a}/": "", "/abc": ""} {
		if _, err := regex(testReader(in)); err.basis != want {
			t.Errorf("regex(%q) basis = %q, want %q", in, err.basis, want)
		}
	}
}
