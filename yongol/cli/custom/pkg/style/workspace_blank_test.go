//ff:func feature=style type=test control=sequence
//ff:what workspace.blank 시험 — 빈 유틸리티는 아무것도 지우지 않고, 시트 사본에서 지우며 CSV-010을 낸다(다른 사본은 그대로)
package style

import (
	"strings"
	"testing"
)

func TestWorkspaceBlank(t *testing.T) {
	a := mustParse(t, "@import \"tailwindcss\";\n@layer components {\n  .a { @apply px-4 bg-nosuch; }\n}\n")
	b, pd := Parse("b.css", []byte("@import \"tailwindcss\";\n@layer components {\n  .b { @apply bg-nosuch; }\n}\n"))
	expectDiags(t, pd)
	w := &workspace{buf: map[*Sheet][]byte{a: append([]byte(nil), a.src...), b: append([]byte(nil), b.src...)}}
	expectDiags(t, w.blank(a, "", "no utility"))
	if string(w.buf[a]) != string(a.src) {
		t.Fatalf("empty text changed the copy: %q", w.buf[a])
	}
	diags := w.blank(a, "bg-nosuch", "Cannot apply unknown utility class `bg-nosuch`")
	expectDiags(t, diags, "CSV-010 3:20")
	if strings.Contains(string(w.buf[a]), "bg-nosuch") || !strings.Contains(string(w.buf[b]), "bg-nosuch") {
		t.Errorf("copies %q %q", w.buf[a], w.buf[b])
	}
	expectDiags(t, w.blank(a, "bg-nosuch", "again"))
}
