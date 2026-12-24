//ff:func feature=tangdown type=test control=sequence
//ff:what Document.tangdownDiags — tangdown 파서 오류(diag.List)를 진단마다 TGP-NNN·줄·열 그대로, 코드 없는 오류는 YGP-004 하나로 옮긴다
package tangdown

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocumentTangdownDiags(t *testing.T) {
	d := &Document{Path: "p.md", Source: []byte("a\n  b\n")}
	err := diag.List{
		{Code: "TGP-013", Level: diagnostic.LevelCheck, Pos: diagnostic.Pos{File: "p.md", Line: 2, Col: 5}, Message: "first"},
		{Code: "TGP-005", Level: diagnostic.LevelCheck, Pos: diagnostic.Pos{File: "p.md", Line: 2}, Message: "second"},
	}
	got := d.tangdownDiags(err)
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "p.md", Line: 2, Col: 5}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "TGP-013", Message: "first", Advice: "See TGP-013 in the tangdown repository DIAGNOSTICS.ko.md (grammar: TANGEUL.ko.md)"},
		{Pos: diagnostic.Pos{File: "p.md", Line: 2, Col: 3}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "TGP-005", Message: "second", Advice: "See TGP-005 in the tangdown repository DIAGNOSTICS.ko.md (grammar: TANGEUL.ko.md)"},
	}
	if len(got) != len(want) || !diagnostic.Equal(got[0], want[0]) || !diagnostic.Equal(got[1], want[1]) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	plain := d.tangdownDiags(errors.New("tiling gap"))
	if len(plain) != 1 || !diagnostic.Equal(plain[0], diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "p.md"}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeTangdownCodec, Message: "tiling gap"}) {
		t.Errorf("uncoded error = %+v", plain)
	}
}
