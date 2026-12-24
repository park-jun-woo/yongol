//ff:func feature=style type=test control=sequence
//ff:what CSL-004 — 앱 시트 컴포넌트의 글자/바탕 대비를 판정하고(같은 토큰은 마지막 값으로), 앱 시트가 없으면 판정하지 않는다
package style

import (
	"strings"
	"testing"
)

func TestStyle15Contrast(t *testing.T) {
	if got := style15Contrast(&Set{}); got != nil {
		t.Errorf("no sheet: %+v", got)
	}

	set := mustSet(t, "@theme {\n  --color-white: #ffffff;\n  --color-blue: #3b82f6;\n}\n@layer components {\n  .btn { @apply bg-blue text-white; }\n}\n")
	got := style15Contrast(set)
	expectFindings(t, got, "6:25")
	if !strings.Contains(got[0].Message, "has contrast 3.68:1, below 4.5:1") {
		t.Errorf("message = %q", got[0].Message)
	}

	last := rbSet(t, "@theme {\n  --color-white: #ffffff;\n  --color-brand: #1d4ed8;\n  --color-brand: #3b82f6;\n}\n@layer components {\n  .btn { @apply bg-brand text-white; }\n}\n")
	got = style15Contrast(last)
	expectFindings(t, got, "7:26")
	if got[0].Pos.File != "specs/style.css" {
		t.Errorf("file = %q", got[0].Pos.File)
	}
	if want := ".btn: text-white (#ffffff) on bg-brand (#3b82f6) has contrast 3.68:1, below 4.5:1"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
}
