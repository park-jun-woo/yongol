//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what templatizer.afterOpen — 두 번째 "{"는 모인 글을 조각으로 내보내고 자리표시자 상태로, 다른 글자는 "{"와 함께 글로 붙이고 글 상태로
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTemplatizerAfterOpen(t *testing.T) {
	cases := []struct {
		value string
		ch    encChar
		want  string
	}{
		{"ab", encChar{c: '{', s: "{", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 4}}, `["ab"] 2 "" ""`},
		{"", encChar{c: '{', s: "{", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}}, `[] 2 "" ""`},
		{"ab", encChar{c: 'x', s: "x", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 4}}, `[] 0 "ab{x" "ab{x"`},
		{"", encChar{c: '\n', s: "\\n", pos: diagnostic.Pos{File: "t.hurl", Line: 1, Col: 2}}, `[] 0 "{\n" "{\\n"`},
	}
	for _, c := range cases {
		tz := &templatizer{r: testReader(""), state: stFirstOpen}
		tz.value.WriteString(c.value)
		tz.encoded.WriteString(c.value)
		tz.afterOpen(c.ch)
		got := fmt.Sprintf("%s %d %q %q", g3DescribeParts(tz.parts), tz.state, tz.value.String(), tz.encoded.String())
		if got != c.want {
			t.Errorf("afterOpen(%q) after %q = %s; want %s", c.ch.s, c.value, got, c.want)
		}
	}
}
