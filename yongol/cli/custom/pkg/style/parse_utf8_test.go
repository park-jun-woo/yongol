//ff:func feature=style type=test control=sequence
//ff:what Parse — 여러 바이트 UTF-8 글자가 앞에 있는 줄에서 열이 글자가 아닌 바이트로 세어지는지 본다
package style

import "testing"

func TestParseUTF8(t *testing.T) {
	// "/* 한글 */ " is 13 bytes but 9 runes: the stray rule is at byte column 14.
	src := "@theme {\n  --color-가: red;\n}\n/* 한글 */ .x {}\n@layer components {\n  .btn { /* 버튼 */ @apply p-4; }\n}\n"
	s := paExpectParse(t, src, "top-level rule", "CSP-003 4:14")
	want := "--color-가 ns=color key=가 sub= reset=false value=\"red\" 2:3 value@2:16\n"
	if got := paTokens(s); got != want {
		t.Errorf("tokens %q, want %q", got, want)
	}
	if len(s.Components) != 1 {
		t.Fatalf("components %q", paComponents(s))
	}
	c := s.Components[0]
	if c.Apply.Line != 6 || c.Apply.Col != 23 || c.Utilities[0].Pos.Col != 30 {
		t.Errorf("@apply at %d:%d, p-4 at col %d, want 6:23 and col 30", c.Apply.Line, c.Apply.Col, c.Utilities[0].Pos.Col)
	}
}
