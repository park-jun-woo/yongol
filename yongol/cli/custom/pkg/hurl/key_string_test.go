//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keyString — 키 글·이스케이프·자리표시자 조각. 비었거나 "["로 시작하면 회복 불가 'key-string'(자리표시자로 시작하면 허용), 잘못된 자리표시자·이스케이프도 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestKeyString(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"abc: x", `1:1 ["abc"]`, "", 3},
		{"a{{x}}b:", `1:1 ["a" {{x@1:4}} "b"]`, "", 7},
		{"{{x}}[a]:", `1:1 [{{x@1:3}} "[a]"]`, "", 8},
		{"a\\:b\\u{41}:", `1:1 ["a:bA"]`, "", 10},
		{"é-1 x", `1:1 ["é-1"]`, "", 3},
		{"[Asserts]", "0:0 []", "1:1 fatal Parsing literal: expecting 'key-string'", 9},
		{": x", "0:0 []", "1:1 fatal Parsing literal: expecting 'key-string'", 0},
		{"{x}", "0:0 []", "1:1 fatal Parsing literal: expecting 'key-string'", 0},
		{"a{{ }}", "0:0 []", "1:5 fatal Parsing template variable: expecting a variable", 4},
		{"a\\q", "0:0 []", "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := keyString(r)
		got := fmt.Sprintf("%d:%d %s", tpl.Line, tpl.Col, g3DescribeParts(tpl.Parts))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("keyString(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
