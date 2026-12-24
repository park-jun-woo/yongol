//ff:func feature=tgmo type=test control=sequence
//ff:what docCalls — do·undo만, 업무 이름을 적고, 모델 별칭이면 쿼리에 묶고(없으면 nil), 다른 별칭은 Model 거짓
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocCalls(t *testing.T) {
	q := &schema.Query{Name: "Q"}
	doc := &ast.Document{Sees: []ast.See{{Alias: "m", Package: "yongol/model"}}, Provides: []ast.Endpoint{{Name: "E", Execs: []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "m", Name: "Q"}},
		{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "m", Name: "Gone"}},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "r", Name: "JSON"}},
		{Kind: ast.RunExec, Case: "c"},
	}}}}
	got := docCalls(doc, map[string]*schema.Query{"Q": q})
	if len(got) != 3 || got[0].Endpoint != "E" || got[0].Query != q || !got[1].Model || got[1].Query != nil || got[2].Model || got[2].Query != nil {
		t.Fatalf("calls: %+v", got)
	}
}
