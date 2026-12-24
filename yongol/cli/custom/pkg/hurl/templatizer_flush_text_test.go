//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what templatizer.flushText — 모인 글이 있으면 글 조각으로 붙이고, 없으면 조각을 더하지 않으며, 어느 쪽이든 value·encoded를 비운다
package hurl

import (
	"fmt"
	"testing"
)

func TestTemplatizerFlushText(t *testing.T) {
	cases := []struct {
		value, encoded string
		want           string
	}{
		{"a\n", "a\\n", `["x" "a\n"] "" ""`},
		{"", "", `["x"] "" ""`},
		{"", "zz", `["x"] "" ""`},
	}
	for _, c := range cases {
		tz := &templatizer{}
		tz.value.WriteString("x")
		tz.flushText()
		tz.value.WriteString(c.value)
		tz.encoded.WriteString(c.encoded)
		tz.flushText()
		got := fmt.Sprintf("%s %q %q", g3DescribeParts(tz.parts), tz.value.String(), tz.encoded.String())
		if got != c.want {
			t.Errorf("flushText with %q/%q = %s; want %s", c.value, c.encoded, got, c.want)
		}
	}
}
