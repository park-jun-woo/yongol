//ff:func feature=style type=test control=sequence
//ff:what blankSheet 시험 — 같은 유틸리티를 모든 자리에서 지우며 자리마다 CSV-010, 이미 지운 자리는 건너뛰고, @apply가 비면 문장째 지운다
package style

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestBlankSheet(t *testing.T) {
	src := "@import \"tailwindcss\";\n\n@layer components {\n  .a { @apply px-4 bg-nosuch; }\n  .b { @apply bg-nosuch; }\n}\n"
	s := mustParse(t, src)
	buf := []byte(src)
	msg := "Cannot apply unknown utility class `bg-nosuch`"
	diags := blankSheet(buf, s, "bg-nosuch", msg)
	expectDiags(t, diags, "CSV-010 4:20", "CSV-010 5:15")
	want := strings.Replace(src, "px-4 bg-nosuch;", "px-4 "+strings.Repeat(" ", len("bg-nosuch"))+";", 1)
	want = strings.Replace(want, "@apply bg-nosuch;", "                 ", 1)
	if string(buf) != want {
		t.Errorf("buffer %q, want %q", buf, want)
	}
	d := diags[0]
	if d.File != "style.css" || d.Level != diagnostic.LevelCheck || d.Phase != diagnostic.PhaseValidate || d.Message != "tailwindcss: "+msg || d.Advice == "" {
		t.Errorf("diagnostic %+v", d)
	}
	expectDiags(t, blankSheet(buf, s, "bg-nosuch", msg))
	expectDiags(t, blankSheet(buf, s, "bg-other", msg))
	if string(buf) != want {
		t.Errorf("second blank changed buffer to %q", buf)
	}
	if string(s.src) != src {
		t.Errorf("sheet source changed: %q", s.src)
	}
}
