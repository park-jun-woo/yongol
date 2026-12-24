//ff:func feature=style type=test control=sequence
//ff:what (*parser).report — 바이트 위치에 parse 단계·check 수준 진단을 코드·메시지·조언과 함께 더하는지 본다
package style

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParserReport(t *testing.T) {
	p := paParser("a\n  b")
	p.report(4, CodeTheme, "msg", "advice")
	p.report(0, CodeSyntax, "second", "")
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "style.css", Line: 2, Col: 3}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeTheme, Message: "msg", Advice: "advice"},
		{Pos: diagnostic.Pos{File: "style.css", Line: 1, Col: 1}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeSyntax, Message: "second"},
	}
	if !reflect.DeepEqual(p.diags, want) {
		t.Errorf("diags %+v, want %+v (report keeps call order)", p.diags, want)
	}
}
