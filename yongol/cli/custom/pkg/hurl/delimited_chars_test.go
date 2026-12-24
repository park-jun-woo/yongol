//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what delimitedChars — 구분자·제어 글자·끝 앞에서 멈추고 커서를 그 글자에 둔다. 글자마다 값·원문·위치(바이트 열), 잘못된 이스케이프는 회복 불가
package hurl

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDelimitedChars(t *testing.T) {
	cases := []struct {
		in, except string
		want       []encChar
		err        string
		idx        int
	}{
		{"ab\"c", "\"", []encChar{
			{c: 'a', s: "a", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}},
			{c: 'b', s: "b", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}},
		}, "", 2},
		{"é\\n\"", "\"", []encChar{
			{c: 'é', s: "é", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}},
			{c: '\n', s: "\\n", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}},
		}, "", 3},
		{"a\tb", "", []encChar{
			{c: 'a', s: "a", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}},
		}, "", 1},
		{"x\\u{41}", "", []encChar{
			{c: 'x', s: "x", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}},
			{c: 'A', s: "\\u{41}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}},
		}, "", 7},
		{"", "", nil, "", 0},
		{"a\\q", "", nil, "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := delimitedChars(r, c.except)
		if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("delimitedChars(%q, %q) = %v, %q, idx %d; want %v, %q, idx %d", c.in, c.except, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
