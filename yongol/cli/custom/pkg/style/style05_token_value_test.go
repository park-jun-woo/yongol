//ff:func feature=style type=test control=sequence
//ff:what CSV-003 — 앱 시트의 잘못된 토큰 값을 값 위치(ValuePos)로 찾고 정상 값은 통과시키는가
package style

import (
	"strings"
	"testing"
)

func TestStyle05TokenValue(t *testing.T) {
	set := rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --color-*: none;\n  --color-a: red;\n  --spacing-md:   var(--x);\n  --brand: anything;\n  --radius-md: 4px;\n  --radius-lg: big;\n}\n")
	got := style05TokenValue(set)
	expectFindings(t, got, "3:14", "4:14", "5:19", "8:16")
	if !strings.Contains(got[3].Message, `value "big" of --radius-lg is not a length`) || got[3].Pos.File != "specs/style.css" {
		t.Errorf("finding %+v", got[3])
	}
	clean := rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --color-*: initial;\n  --color-a: #FFF;\n  --aspect-video: 16 / 9;\n  --font-sans: Inter, sans-serif;\n}\n")
	if got := style05TokenValue(clean); len(got) != 0 {
		t.Errorf("valid values: %v", got)
	}
}
