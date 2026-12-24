//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Parse 로캘 — en이면 영어 TANGDOWN(codec/en)을 AST와 주제 줄로 읽고 한국어 문서는 TGP, 모르는 로캘(빈 값 포함)은 파싱하지 않고 TGP 하나
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseLocale(t *testing.T) {
	src := []byte("# Op\n\n## tangdown:Subject\n- this document is `Op` of `p`\n\n## tangdown:Cases\n- in case of `go`\n  1. `step` is a general rule\n")
	en, diags := Parse("p/Op.md", src, KindFlow, "en")
	if len(diags) != 0 || en.AST == nil || en.AST.Subject != "Op" || en.AST.SubjectSpan.Line != 4 || len(en.AST.Cases) != 1 {
		t.Fatalf("en parse = %+v, %v", en, diags)
	}
	if _, diags := Parse("p/Op.md", []byte(infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n")), KindFlow, "en"); len(diags) == 0 || diags[0].Code != "TGP-002" {
		t.Errorf("Korean document read as en: %v", diags)
	}
	for _, locale := range []string{"", "KO", "ja"} {
		d, diags := Parse("p/Op.md", src, KindFlow, locale)
		if d.AST != nil || len(diags) != 1 || diags[0].Code != CodeTangdownCodec || diags[0].Pos != (diagnostic.Pos{File: "p/Op.md"}) || diags[0].Advice == "" {
			t.Errorf("locale %q: %+v, %v", locale, d, diags)
		}
	}
}
