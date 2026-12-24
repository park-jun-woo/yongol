//ff:func feature=style type=test control=sequence
//ff:what CSL-006 — @custom-variant dark를 선언했는데 dark: 유틸리티가 없으면 선언 위치에 보고하고, 앱 시트·선언이 없거나 dark:가 있으면 넘어간다
package style

import "testing"

func TestStyle18DarkUnused(t *testing.T) {
	if got := style18DarkUnused(&Set{}); got != nil {
		t.Errorf("no sheet: %+v", got)
	}
	if got := style18DarkUnused(mustSet(t, "@layer components {\n  .a { @apply bg-ink; }\n}\n")); got != nil {
		t.Errorf("no dark variant: %+v", got)
	}
	unused := "@import \"tailwindcss\";\n@custom-variant dark (&:where(.dark, .dark *));\n@layer components {\n  .a { @apply bg-ink hover:bg-white; }\n}\n"
	got := style18DarkUnused(mustSet(t, unused))
	expectFindings(t, got, "2:1")
	if want := "@custom-variant dark is declared but no utility has dark:"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
	used := "@custom-variant dark (&:where(.dark, .dark *));\n@layer components {\n  .a { @apply bg-ink; }\n  .b { @apply md:dark:bg-white; }\n}\n"
	if got := style18DarkUnused(mustSet(t, used)); got != nil {
		t.Errorf("dark used: %+v", got)
	}
}
