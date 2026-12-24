//ff:func feature=tangdown type=test control=sequence
//ff:what Document.checkRef — .. 별칭이면 사안을 선언한 자원 문서를 표로, 다른 별칭이면 빈 표로, 전이면 from/to를 채운다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCheckRef(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	owners := map[string]string{caseKey(".", "a → b"): "things"}
	got := d.checkRef("c", "n", "자원", "a → b", ast.Span{Line: 2}, owners)
	want := CheckRef{Op: "op", Case: "c", Node: "n", Alias: "자원", Table: "things", Target: "a → b", Kind: CaseTransition, From: "a", To: "b", Pos: d.pos(2)}
	if got != want {
		t.Errorf("checkRef = %+v, want %+v", got, want)
	}
	other := d.checkRef("", "", "외부", "a → b", ast.Span{Line: 3}, owners)
	if other.Table != "" || other.Kind != CaseTransition || other.Case != "" || other.Node != "" {
		t.Errorf("other alias = %+v", other)
	}
}
