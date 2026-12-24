//ff:func feature=style type=test control=sequence
//ff:what CSV-004 — 한 시트 안의 같은 토큰 둘째 선언부터 찾고(첫 줄을 알림), 중복이 없으면 통과시키는가
package style

import (
	"testing"
)

func TestStyle06DuplicateToken(t *testing.T) {
	set := rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --color-a: #111;\n  --color-b: #222;\n  --color-a: #333;\n  --color-a: #444;\n  --color-b: #555;\n}\n")
	got := style06DuplicateToken(set)
	expectFindings(t, got, "5:3", "6:3", "7:3")
	if got[1].Message != "--color-a is already declared on line 3" || got[2].Message != "--color-b is already declared on line 4" || got[2].Pos.File != "specs/style.css" {
		t.Errorf("findings %+v", got)
	}
	if got := style06DuplicateToken(rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --color-a: #111;\n}\n@theme {\n  --color-b: #111;\n}\n")); len(got) != 0 {
		t.Errorf("no duplicates: %v", got)
	}
}
