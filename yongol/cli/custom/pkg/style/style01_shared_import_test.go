//ff:func feature=style type=test control=iteration dimension=1
//ff:what CSV-001 — 앱 시트의 import 없음·다른 경로·둘째 import·늦은 import를 위치와 함께 찾고 정상 시트는 통과시키는가
package style

import (
	"strings"
	"testing"
)

func TestStyle01SharedImport(t *testing.T) {
	theme := "@theme {\n  --color-a: #fff;\n}\n"
	cases := []struct {
		name, src string
		want      []string
		message   string
	}{
		{"tailwindcss first", "@import \"tailwindcss\";\n" + theme, nil, ""},
		{"tailwindcss only", "@import \"tailwindcss\";\n", nil, ""},
		{"no import", theme, []string{"0:0"}, "does not import tailwindcss"},
		{"other file", "@import \"base.css\";\n", []string{"1:1"}, `imports "base.css"`},
		{"second import", "@import \"tailwindcss\";\n@import \"extra.css\";\n" + theme, []string{"2:1"}, `imports "extra.css"`},
		{"import after a token", theme + "@import \"tailwindcss\";\n", []string{"4:1"}, "not the first statement"},
	}
	for _, tc := range cases {
		got := style01SharedImport(rbSet(t, tc.src))
		expectFindings(t, got, tc.want...)
		if len(got) > 0 && !strings.Contains(got[0].Message, tc.message) {
			t.Errorf("%s: message %q, want %q", tc.name, got[0].Message, tc.message)
		}
	}
	if got := style01SharedImport(&Set{Dir: "specs"}); got != nil {
		t.Errorf("no sheet: %v", got)
	}
}
