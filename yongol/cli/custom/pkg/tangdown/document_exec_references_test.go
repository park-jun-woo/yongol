//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.execReferences — do 인자 가운데 맥락 값만(1단계·2단계) 그 함수 소유·문장 줄의 argument 참조로 만들고 리터럴은 넘긴다
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentExecReferences(t *testing.T) {
	d := bindDoc(KindFlow, "Run")
	d.AST.Provides = []ast.Endpoint{{Execs: []ast.Exec{{
		Func: &ast.Ref{Alias: "모델", Name: "JobFind"},
		Args: []ast.DoArg{
			{Name: "id", Kind: ast.CtxArg, Value: "request", Sub: "id"},
			{Name: "s", Kind: ast.StringArg, Value: "x"},
			{Name: "n", Kind: ast.NumberArg, Value: "1"},
			{Name: "all", Kind: ast.CtxArg, Value: "jobs"},
		},
		Line: 3,
	}}}}
	got := d.execReferences()
	if len(got) != 2 {
		t.Fatalf("execReferences = %+v", got)
	}
	if !slices.Equal(got[0].Steps, []string{"request", "id"}) || !slices.Equal(got[1].Steps, []string{"jobs"}) {
		t.Errorf("steps: %v, %v", got[0].Steps, got[1].Steps)
	}
	for _, r := range got {
		if r.Doc != "Run" || r.Kind != KindFlow || r.Site != "argument" || r.Owner != "모델.JobFind" || r.Pos.Line != 3 {
			t.Errorf("reference: %+v", r)
		}
	}
}
