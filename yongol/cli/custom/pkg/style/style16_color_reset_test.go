//ff:func feature=style type=test control=iteration dimension=1
//ff:what CSL-005 — 앱 시트가 --color-*나 --*를 재설정하지 않으면 시트 파일에 보고하고, 앱 시트가 없으면 판정하지 않는다
package style

import (
	"strings"
	"testing"
)

func TestStyle16ColorReset(t *testing.T) {
	if got := style16ColorReset(&Set{}); got != nil {
		t.Errorf("no sheet: %+v", got)
	}
	cases := []struct {
		src  string
		want int
	}{
		{"@theme {\n  --color-*: initial;\n  --color-ink: #000;\n}\n", 0},
		{"@theme {\n  --*: initial;\n}\n", 0},
		{"@theme {\n  --spacing-*: initial;\n  --color-ink: #000;\n}\n", 1},
		{"@theme {\n  --color-ink: #000;\n}\n", 1},
		{"", 1},
	}
	for _, tc := range cases {
		got := style16ColorReset(mustSet(t, tc.src))
		if len(got) != tc.want || (tc.want == 1 && (got[0].Pos.File != "style.css" || got[0].Pos.Line != 0 || !strings.Contains(got[0].Message, "--color-* is not reset"))) {
			t.Errorf("style16ColorReset(%q) = %+v, want %d findings", tc.src, got, tc.want)
		}
	}
}
