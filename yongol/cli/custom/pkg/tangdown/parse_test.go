//ff:func feature=tangdown type=test control=sequence
//ff:what Parse — tangdown 절 없는 md는 YGP-003, 영어 헤더 문서와 모르는 언어는 AST 없이 TGP 진단을, 정상 문서는 AST와 주제 줄을 낸다
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParse(t *testing.T) {
	bad, diags := Parse("p/a.md", []byte("# x\n\n## tangdown:Subject\n- this document is `a`\n"), KindFlow, "ko")
	if bad.AST != nil || bad.Path != "p/a.md" || bad.Kind != KindFlow || string(bad.Source) == "" {
		t.Fatalf("failed parse document = %+v", bad)
	}
	if len(diags) != 1 || diags[0].Code != "TGP-002" || diags[0].Phase != diagnostic.PhaseParse || diags[0].Level != diagnostic.LevelCheck {
		t.Fatalf("diags = %v", diags)
	}
	if diags[0].Pos != (diagnostic.Pos{File: "p/a.md", Line: 3, Col: 1}) || diags[0].Message != `unknown tangdown section: "Subject"` {
		t.Errorf("diag = %+v", diags[0])
	}
	readme, diags := Parse("services/README.md", []byte("# 안내\n\n일반 문서\n"), KindResource, "ko")
	if readme.AST != nil || len(diags) != 1 || diags[0].Code != CodeNotTangdown || diags[0].Pos != (diagnostic.Pos{File: "services/README.md"}) {
		t.Errorf("readme = %+v, %v", readme, diags)
	}
	if odd, diags := Parse("p/Op.md", []byte(infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n")), KindFlow, "ja"); odd.AST != nil || len(diags) != 1 || diags[0].Code != CodeTangdownCodec || diags[0].Pos != (diagnostic.Pos{File: "p/Op.md"}) {
		t.Errorf("unknown locale = %+v, %v", odd, diags)
	}
	good, diags := Parse("p/Op.md", []byte(infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n")), KindFlow, "ko")
	if len(diags) != 0 || good.AST == nil || good.AST.Subject != "Op" || good.AST.SubjectSpan.Line != 4 {
		t.Errorf("good parse = %+v, %v", good, diags)
	}
}
