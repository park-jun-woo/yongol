//ff:func feature=style type=test control=sequence
//ff:what CSV-002 — 앱 시트의 네임스페이스 밖·키 없음·키 꼴·하위 속성 토큰 이름을 위치 순으로 찾고 정상 이름은 통과시키는가
package style

import (
	"strings"
	"testing"
)

func TestStyle04TokenName(t *testing.T) {
	set := rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --color-*: initial;\n  --brand: #fff;\n  --color: #fff;\n  --color-Primary: #fff;\n  --text-xl--foo: 1;\n  --spacing: 0.25rem;\n  --text-xl--line-height: 1.5;\n}\n")
	got := style04TokenName(set)
	expectFindings(t, got, "4:3", "5:3", "6:3", "7:3")
	if got[0].Pos.File != "specs/style.css" || !strings.Contains(got[0].Advice, "theme namespaces") {
		t.Errorf("finding %+v", got[0])
	}
	clean := rbSet(t, "@import \"tailwindcss\";\n@theme {\n  --*: initial;\n  --color-a: #fff;\n  --radius: 4px;\n}\n")
	if got := style04TokenName(clean); len(got) != 0 {
		t.Errorf("valid names: %v", got)
	}
}
