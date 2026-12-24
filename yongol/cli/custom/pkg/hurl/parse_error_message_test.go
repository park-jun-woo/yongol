//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what parseError.message — "설명: 고칠 점"(인자 끼움, 이름 오류는 Did you mean 또는 유효 값 목록)
package hurl

import "testing"

func TestParseErrorMessage(t *testing.T) {
	cases := []struct {
		kind errKind
		arg  string
		want string
	}{
		{errDuplicateSection, "", "Parsing section: the section is already defined"},
		{errSpace, "ignored", "Parsing space: expecting a space"},
		{errExpecting, "]", "Parsing literal: expecting ']'"},
		{errExpecting, "line_terminator", "Parsing literal: expecting 'line_terminator'"},
		{errRegexExpr, "missing closing ): `(a`", "Parsing regex: invalid Regex expression: missing closing ): `(a`"},
		{errVariable, "you can not use null as a variable name", "Parsing variable: you can not use null as a variable name"},
		{errMultilineAttribute, "foo", "Parsing multiline: Invalid attribute foo"},
		{errMethod, "get", "Parsing method: the HTTP method <get> is not valid. Did you mean GET?"},
		{errMethod, "FOO", "Parsing method: the HTTP method <FOO> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH"},
		{errInvalidDurationUnit, "m", "Parsing duration: the duration unit is not valid. Did you mean ms?"},
		{errInvalidDurationUnit, "min", "Parsing duration: the duration unit is not valid. Valid values are ms, s"},
		{errInvalidOption, "retri", "Parsing option: the option name is not valid. Did you mean retry?"},
		{errRequestSectionName, "Cookie", "Parsing request section name: the section is not valid. Did you mean Cookies?"},
		{errRequestSectionName, "Foo", "Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options"},
		{errResponseSectionName, "assert", "Parsing response section name: the section is not valid. Did you mean Asserts?"},
		{errResponseSectionName, "Foo", "Parsing response section name: the section is not valid. Valid values are Captures or Asserts"},
	}
	for _, c := range cases {
		e := &parseError{kind: c.kind, arg: c.arg}
		if got := e.message(); got != c.want {
			t.Errorf("message(%d, %q) = %q, want %q", c.kind, c.arg, got, c.want)
		}
	}
}
