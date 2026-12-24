//ff:func feature=style type=test control=iteration dimension=1
//ff:what Parse — 부분집합 밖 문장(CSP-002~008, CSP-009)을 하나씩 정확한 줄:열과 메시지로 보고하는지 본다
package style

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		name, src, msg string
		want           []string
	}{
		// CSP-002 syntax
		{"unclosed block", "@theme {\n  --color-a: red;\n", "block is not closed by }", []string{"CSP-002 1:8"}},
		{"unclosed comment", "@import \"tailwindcss\";\n/* x", "comment is not closed by */", []string{"CSP-002 2:1"}},
		{"unclosed string", "@theme {\n  --font-a: \"x;\n}\n", "string is not closed on its line", []string{"CSP-002 2:13"}},
		{"nul byte", "@theme {\n  --color-a: r\x00d;\n}\n", "NUL byte", []string{"CSP-002 2:15"}},
		{"unmatched brace", "}\n@theme {}\n", "unmatched }", []string{"CSP-002 1:1"}},
		{"unmatched paren", "@theme {}\n  )", "unmatched )", []string{"CSP-002 2:3"}},
		{"unmatched bracket", "]", "unmatched ]", []string{"CSP-002 1:1"}},
		{"bad url", "@import url(a b);", "malformed url()", []string{"CSP-004 1:1", "CSP-002 1:9"}},
		// CSP-003 top-level statements
		{"top-level rule", "@import \"tailwindcss\";\n\n.btn { color: red; }\n", "top-level rule is not in the subset", []string{"CSP-003 3:1"}},
		{"utility", "@utility tab-4 {\n  tab-size: 4;\n}\n", "@utility is not in the subset", []string{"CSP-003 1:1"}},
		{"media", "@theme {}\n@media (min-width: 40rem) {\n  .a { color: red; }\n}\n", "use variants in @apply", []string{"CSP-003 2:1"}},
		{"keyframes upper", "@KeyFrames spin { to { rotate: 1turn; } }", "@keyframes is not in the subset", []string{"CSP-003 1:1"}},
		{"layer base", "@layer base {\n  h1 { font-size: 2rem; }\n}\n", "@layer base is not in the subset", []string{"CSP-003 1:1"}},
		{"layer order", "@import \"tailwindcss\";\n@layer theme, base, components;\n", "@layer without a block", []string{"CSP-003 2:1"}},
		// CSP-004 @import
		{"import url", "@import url(theme.css);", "one quoted path and no options", []string{"CSP-004 1:1"}},
		{"import option", "@import \"tailwindcss\";\n  @import \"x.css\" prefix(tw);", "one quoted path", []string{"CSP-004 2:3"}},
		{"import block", "@import \"x.css\" { }", "@import has a block", []string{"CSP-004 1:1"}},
		{"import no semicolon", "@import \"tailwindcss\"", "@import is not closed by ;", []string{"CSP-002 1:1"}},
		{"import empty", "@import;", "one quoted path", []string{"CSP-004 1:1"}},
		// CSP-005 @theme
		{"theme option", "@theme inline {\n  --color-a: red;\n}\n", "@theme option inline is not in the subset", []string{"CSP-005 1:8"}},
		{"theme no block", "@theme;", "@theme has no block", []string{"CSP-005 1:1"}},
		{"theme property", "@theme {\n  color: red;\n}\n", "only --name: value; declarations", []string{"CSP-005 2:3"}},
		{"theme keyframes", "@theme {\n  @keyframes spin {\n    to { rotate: 360deg; }\n  }\n}\n", "@keyframes in @theme is not in the subset", []string{"CSP-005 2:3"}},
		{"theme no value", "@theme {\n  --color-a: ;\n}\n", "--color-a has no value", []string{"CSP-005 2:3"}},
		{"theme no colon", "@theme {\n  --color-* initial;\n}\n", "--color-* has no ':'", []string{"CSP-005 2:3"}},
		{"theme block value", "@theme {\n  --color-a: { red };\n}\n", "--color-a has a block value", []string{"CSP-005 2:3"}},
		// CSP-006 selectors
		{"compound", "@layer components {\n  .btn.primary { @apply p-4; }\n}\n", `component selector ".btn.primary" is not one class`, []string{"CSP-006 2:3"}},
		{"pseudo", "@layer components {\n  .btn:hover { @apply p-4; }\n}\n", `".btn:hover"`, []string{"CSP-006 2:3"}},
		{"child", "@layer components {\n  .list > .item { @apply p-4; }\n}\n", `".list > .item"`, []string{"CSP-006 2:3"}},
		{"descendant", "@layer components {\n  .card .title { @apply p-4; }\n}\n", `".card .title"`, []string{"CSP-006 2:3"}},
		{"element", "@layer components {\n  button { @apply p-4; }\n}\n", `"button"`, []string{"CSP-006 2:3"}},
		{"no selector", "@layer components {\n  { @apply p-4; }\n}\n", "component selector (none)", []string{"CSP-006 2:3"}},
		// CSP-007 component bodies
		{"property", "@layer components {\n  .btn {\n    color: red;\n  }\n}\n", "component .btn has a statement other than @apply", []string{"CSP-007 2:3", "CSP-007 3:5"}},
		{"nested rule", "@layer components {\n  .card {\n    @apply p-4;\n    &:hover { @apply p-2; }\n  }\n}\n", "has a statement other than @apply", []string{"CSP-007 4:5"}},
		{"second apply", "@layer components {\n  .btn {\n    @apply p-4;\n    @apply m-2;\n  }\n}\n", "second @apply in component .btn", []string{"CSP-007 4:5"}},
		{"apply block", "@layer components {\n  .btn { @apply { p-4 } }\n}\n", "@apply has a block", []string{"CSP-007 2:3", "CSP-007 2:10"}},
		{"no apply", "@layer components {\n  .btn { }\n}\n", "component .btn has no @apply", []string{"CSP-007 2:3"}},
		{"not a rule", "@layer components {\n  @apply p-4;\n}\n", "is not a component rule", []string{"CSP-007 2:3"}},
		// CSP-008 @custom-variant
		{"variant block", "@custom-variant dark {\n  &:where(.dark *) { @slot; }\n}\n", "block form is not in the subset", []string{"CSP-008 1:1"}},
		{"variant name", "@custom-variant midnight (&:where([data-theme=midnight] *));", "only @custom-variant dark", []string{"CSP-008 1:1"}},
		{"variant selector", "@import \"tailwindcss\";\n@custom-variant dark (&:is(.dark *));", `dark selector "(&:is(.dark *))" is not an official form`, []string{"CSP-008 2:1"}},
		{"variant twice", "@custom-variant dark (&:where(.dark, .dark *));\n@custom-variant dark (&:where([data-theme=dark], [data-theme=dark] *));", "declared twice", []string{"CSP-008 2:1"}},
		// CSP-009 empty @apply
		{"empty apply", "@layer components {\n  .btn { @apply ; }\n}\n", "@apply has no utility", []string{"CSP-009 2:10"}},
		{"comment apply", "@layer components {\n  .btn {\n    @apply /* none */;\n  }\n}\n", "@apply has no utility", []string{"CSP-009 3:5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { paExpectParse(t, tc.src, tc.msg, tc.want...) })
	}
}
