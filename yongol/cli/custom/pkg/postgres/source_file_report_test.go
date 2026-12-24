//ff:func feature=postgres type=test control=sequence
//ff:what sourceFile.report — 진단을 오프셋 위치·코드·메시지와 함께 순서대로 쌓는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSourceFileReport(t *testing.T) {
	f := newSourceFile("x.sql", "ab\ncd")
	f.report(4, schema.CodeSyntax, "first")
	f.report(0, schema.CodeUnknownTable, "second")
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "x.sql", Line: 2, Col: 2}, Code: schema.CodeSyntax, Message: "first"},
		{Pos: diagnostic.Pos{File: "x.sql", Line: 1, Col: 1}, Code: schema.CodeUnknownTable, Message: "second"},
	}
	if len(f.diags) != len(want) || !diagnostic.Equal(f.diags[0], filledDiag(want[0])) || !diagnostic.Equal(f.diags[1], filledDiag(want[1])) {
		t.Errorf("diags = %+v, want %+v", f.diags, want)
	}
}
