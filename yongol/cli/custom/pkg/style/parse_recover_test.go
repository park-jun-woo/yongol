//ff:func feature=style type=test control=sequence
//ff:what Parse — 보고한 문장을 건너뛰고 뒤 문장을 계속 읽으며 여러 @theme·@layer 블록을 순서대로 모으는지 본다
package style

import (
	"testing"
)

func TestParseRecover(t *testing.T) {
	src := `@IMPORT 'tailwindcss';
.stray { color: red; }
@theme {
  ;
  --color-a: red;
}
@media print { .a { color: red; } }
@custom-variant dark (&:where([data-theme="dark"], [data-theme="dark"] *));
@theme {
  --color-b: blue;
}
@layer components {
  .a { @apply p-4 }
  .b { ; @apply m-2; ; }
}
@layer components {
  .c { @APPLY hover:x; }
}
`
	s := paExpectParse(t, src, "top-level rule", "CSP-003 2:1", "CSP-003 7:1")
	if len(s.Imports) != 1 || s.Imports[0].Path != "tailwindcss" {
		t.Errorf("Imports %+v", s.Imports)
	}
	if s.Dark == nil || s.Dark.Strategy != DarkData || s.Dark.Selector != `&:where([data-theme="dark"], [data-theme="dark"] *)` || s.Dark.Pos.Line != 8 {
		t.Errorf("Dark %+v", s.Dark)
	}
	wantTokens := `--color-a ns=color key=a sub= reset=false value="red" 5:3 value@5:14
--color-b ns=color key=b sub= reset=false value="blue" 10:3 value@10:14
`
	if got := paTokens(s); got != wantTokens {
		t.Errorf("tokens:\n%s\nwant:\n%s", got, wantTokens)
	}
	// .a has no ";": its span ends at the "}" (offset 259), not after it.
	wantComponents := `.a 13:3 apply@13:8 span=248-259 [p-4]
.b 14:3 apply@14:10 span=270-281 [m-2]
.c 17:3 apply@17:8 span=315-330 [hover:x]
`
	if got := paComponents(s); got != wantComponents {
		t.Errorf("components:\n%s\nwant:\n%s", got, wantComponents)
	}
}
