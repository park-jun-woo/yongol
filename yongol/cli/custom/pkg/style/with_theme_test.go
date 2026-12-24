//ff:func feature=style type=test control=sequence
//ff:what withTheme — 앱 시트의 테마(중복 토큰은 마지막 값)로 판정하고, 시트가 없으면 판정하지 않는다
package style

import (
	"fmt"
	"testing"
)

func TestWithTheme(t *testing.T) {
	set := &Set{Dir: "specs", Shared: mustParse(t, "@theme {\n  --color-a: #111;\n  --color-b: #222;\n  --color-a: #333;\n}\n")}
	var seen []string
	got := withTheme(set, func(th theme) []finding {
		for _, tok := range th.Tokens {
			seen = append(seen, tok.Name+"="+tok.Value)
		}
		return []finding{{Message: "judged"}}
	})
	if s := fmt.Sprint(seen); s != "[--color-a=#333 --color-b=#222]" {
		t.Errorf("theme tokens = %s", s)
	}
	if len(got) != 1 || got[0].Message != "judged" {
		t.Errorf("findings = %+v", got)
	}
	called := false
	if got := withTheme(&Set{}, func(theme) []finding { called = true; return []finding{{}} }); got != nil || called {
		t.Errorf("no sheet: %+v, judge called %v", got, called)
	}
}
