//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what templatizer.step — 상태마다 글자 하나의 처리({ {{ } }}, 식 시작 위치는 처음 한 번만, 빈 식 오류, 모르는 상태는 그대로)
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTemplatizerStep(t *testing.T) {
	at3 := diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}
	cases := []struct {
		state     int
		exprStart *diagnostic.Pos
		value     string
		ch        encChar
		want      string
	}{
		{stString, nil, "a", encChar{c: '{', s: "{", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}}, `| [] 1 "a" "" -`},
		{stString, nil, "a", encChar{c: '\t', s: "\\t", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}}, `| [] 0 "a\t" "" -`},
		{stFirstOpen, nil, "a", encChar{c: '{', s: "{", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}}, `| ["a"] 2 "" "" -`},
		{stFirstOpen, nil, "a", encChar{c: 'x', s: "x", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}}, `| [] 0 "a{x" "" -`},
		{stTemplate, nil, "", encChar{c: 'x', s: "x", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 5}}, `| [] 2 "x" "x" 1:5`},
		{stTemplate, &at3, "x", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 6}}, `| [] 3 "x" "}" 1:3`},
		{stFirstClose, &at3, "x", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 5}}, `| [{{x@1:3}}] 0 "" "" -`},
		{stFirstClose, &at3, "", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 4}}, `1:3 fatal Parsing template variable: expecting a variable| [] 3 "" "" 1:3`},
		{99, nil, "a", encChar{c: 'x', s: "x", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}}, `| [] 99 "a" "" -`},
	}
	for _, c := range cases {
		tz := &templatizer{r: testReader(""), state: c.state, exprStart: c.exprStart}
		tz.value.WriteString(c.value)
		tz.encoded.WriteString(c.value)
		err := tz.step(c.ch)
		start := "-"
		if tz.exprStart != nil {
			start = fmt.Sprintf("%d:%d", tz.exprStart.Line, tz.exprStart.Col)
		}
		got := fmt.Sprintf("%s| %s %d %q %q %s", describeError(err), g3DescribeParts(tz.parts), tz.state, tz.value.String(), tz.raw.String(), start)
		if got != c.want {
			t.Errorf("step(%q) in state %d = %s; want %s", c.ch.s, c.state, got, c.want)
		}
	}
}
