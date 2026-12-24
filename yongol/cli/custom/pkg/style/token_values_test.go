//ff:func feature=style type=test control=sequence
//ff:what tokenValues — 이름공간의 키를 값에 대응시키고 같은 키는 나중 값이 이기며 재설정·다른 이름공간은 뺀다
package style

import (
	"fmt"
	"testing"
)

func TestTokenValues(t *testing.T) {
	s := mustParse(t, "@theme {\n  --color-*: initial;\n  --color-primary: #fdb801;\n  --color-ink: #1c1b17;\n  --color-primary: #ebaa00;\n  --text-xl: 1.25rem;\n}\n")
	got := tokenValues(s.Tokens, "color")
	if want := "map[ink:#1c1b17 primary:#ebaa00]"; fmt.Sprint(got) != want {
		t.Errorf("tokenValues(color) = %v, want %s", got, want)
	}
	if got := tokenValues(s.Tokens, "radius"); got == nil || len(got) != 0 {
		t.Errorf("tokenValues(radius) = %#v, want empty map", got)
	}
}
