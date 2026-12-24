//ff:func feature=style type=test control=iteration dimension=1
//ff:what Parse — 정상 시트의 Imports·Dark·토큰(이름·네임스페이스·키·하위·Reset·값·ValuePos)·컴포넌트·유틸리티 모델을 본다
package style

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseModel(t *testing.T) {
	src := `@import "tailwindcss";
@custom-variant dark (&:where(.dark, .dark *));

@theme {
  --color-primary: oklch(0.6 0.2 250);
  --text-xl--line-height: 1.75   /* c */ ;
  --color-*: initial;
  --spacing: 0.25rem;
  --brand-x: 1px
}
@layer components {
  .btn {
    @apply px-0.5 dark:hover:bg-primary/90! !p-4 [&:hover]:underline;
  }
}
`
	s := mustParse(t, src)
	if s.File != "style.css" || string(s.src) != src {
		t.Errorf("File %q, src kept %t", s.File, string(s.src) == src)
	}
	wantImports := []Import{{Path: "tailwindcss", Pos: diagnostic.Pos{File: "style.css", Line: 1, Col: 1}}}
	if !reflect.DeepEqual(s.Imports, wantImports) {
		t.Errorf("Imports %+v, want %+v", s.Imports, wantImports)
	}
	wantDark := &Variant{Name: "dark", Selector: "&:where(.dark, .dark *)", Strategy: DarkClass, Pos: diagnostic.Pos{File: "style.css", Line: 2, Col: 1}}
	if !reflect.DeepEqual(s.Dark, wantDark) {
		t.Errorf("Dark %+v, want %+v", s.Dark, wantDark)
	}
	wantTokens := `--color-primary ns=color key=primary sub= reset=false value="oklch(0.6 0.2 250)" 5:3 value@5:20
--text-xl--line-height ns=text key=xl sub=line-height reset=false value="1.75" 6:3 value@6:27
--color-* ns=color key=* sub= reset=true value="initial" 7:3 value@7:14
--spacing ns=spacing key= sub= reset=false value="0.25rem" 8:3 value@8:14
--brand-x ns= key=brand-x sub= reset=false value="1px" 9:3 value@9:14
`
	if got := paTokens(s); got != wantTokens {
		t.Errorf("tokens:\n%s\nwant:\n%s", got, wantTokens)
	}
	for _, k := range s.Tokens {
		if k.Pos.File != "style.css" || k.ValuePos.File != "style.css" {
			t.Errorf("token %s positions not in style.css: %+v %+v", k.Name, k.Pos, k.ValuePos)
		}
	}
	applyOff := len(src) - len("@apply px-0.5 dark:hover:bg-primary/90! !p-4 [&:hover]:underline;\n  }\n}\n")
	wantComponents := ".btn 12:3 apply@13:5 span=" + strconv.Itoa(applyOff) + "-" + strconv.Itoa(applyOff+len("@apply px-0.5 dark:hover:bg-primary/90! !p-4 [&:hover]:underline;")) +
		" [px-0.5 dark:hover:bg-primary/90! !p-4 [&:hover]:underline]\n"
	if got := paComponents(s); got != wantComponents {
		t.Errorf("components:\n%s\nwant:\n%s", got, wantComponents)
	}
	wantUtilities := `px-0.5 [] base=px-0.5 important=false 13:12 off=` + strconv.Itoa(applyOff+7) + `
dark:hover:bg-primary/90! ["dark" "hover"] base=bg-primary/90 important=true 13:19 off=` + strconv.Itoa(applyOff+14) + `
!p-4 [] base=p-4 important=true 13:45 off=` + strconv.Itoa(applyOff+40) + `
[&:hover]:underline ["[&:hover]"] base=underline important=false 13:50 off=` + strconv.Itoa(applyOff+45) + `
`
	if got := paUtilities(s.Components[0].Utilities); got != wantUtilities {
		t.Errorf("utilities:\n%s\nwant:\n%s", got, wantUtilities)
	}
}
