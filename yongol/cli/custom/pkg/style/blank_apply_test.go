//ff:func feature=style type=test control=sequence
//ff:what blankApply 시험 — 유틸리티가 하나라도 남으면 그대로, 모두 지워졌으면 @apply 문장(;까지)을 공백으로
package style

import (
	"bytes"
	"strings"
	"testing"
)

func TestBlankApply(t *testing.T) {
	src := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4 bg-x; }\n}\n"
	s := mustParse(t, src)
	c := s.Components[0]
	half := strings.Replace(src, "bg-x", "    ", 1)
	buf := []byte(half)
	blankApply(buf, c)
	if string(buf) != half {
		t.Errorf("one utility left: buffer changed to %q", buf)
	}
	copy(buf[c.Utilities[0].off:], bytes.Repeat([]byte(" "), len("px-4")))
	blankApply(buf, c)
	want := strings.Replace(src, "@apply px-4 bg-x;", strings.Repeat(" ", len("@apply px-4 bg-x;")), 1)
	if string(buf) != want {
		t.Errorf("all utilities blank: buffer %q, want %q", buf, want)
	}
	if string(s.src) != src {
		t.Errorf("sheet source changed: %q", s.src)
	}
}
