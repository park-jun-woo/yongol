//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what templatizer.afterClose — "}" 아닌 글자는 "}"와 함께 식에 붙고, "}"면 식을 읽어 자리표시자로 닫는다(공백 허용, 나머지는 무시 진단, 빈 식은 회복 불가)
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTemplatizerAfterClose(t *testing.T) {
	cases := []struct {
		encoded, raw string
		ch           encChar
		want         string
		ignored      string
	}{
		{"x", "x}", encChar{c: 'y', s: "y", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 5}},
			`| [] 3 "x}y" "x}y" "x}y" start=true`, "[]"},
		{" x ", " x }", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 7}},
			`| [{{x@1:4}}] 0 "" "" "" start=false`, "[]"},
		{"a b", "a b}", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 7}},
			`| [{{a@1:3}}] 0 "" "" "" start=false`,
			`[t.hurl:1:3: HUP-003 [check]: Hurl 6.0.0 reads "{{a b}}" as {{a}} and ignores the rest]`},
		{"", "}", encChar{c: '}', s: "}", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 4}},
			`1:3 fatal Parsing template variable: expecting a variable| [] 3 "" "" "}" start=true`, "[]"},
	}
	for _, c := range cases {
		r := testReader("")
		start := diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}
		tz := &templatizer{r: r, state: stFirstClose, exprStart: &start}
		tz.value.WriteString(c.encoded)
		tz.encoded.WriteString(c.encoded)
		tz.raw.WriteString(c.raw)
		err := tz.afterClose(c.ch)
		got := fmt.Sprintf("%s| %s %d %q %q %q start=%t", describeError(err), g3DescribeParts(tz.parts), tz.state, tz.value.String(), tz.encoded.String(), tz.raw.String(), tz.exprStart != nil)
		ignored := fmt.Sprint(*r.ignored)
		if got != c.want || ignored != c.ignored {
			t.Errorf("afterClose(%q) after %q = %s, ignored %s; want %s, ignored %s", c.ch.s, c.encoded, got, ignored, c.want, c.ignored)
		}
	}
}
