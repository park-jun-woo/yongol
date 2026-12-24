//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.references — 규칙·사안 필수·업무 필수·do 인자 경로를 절 차례로 모으는지 본다
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentReferences(t *testing.T) {
	d := &Document{Kind: KindFlow, AST: &ast.Document{
		Subject: "Do",
		Sees:    []ast.See{{Alias: "모델", Package: pathModel}},
		Rules:   []ast.InlineRule{{Name: "규칙", Using: &ast.Ref{Alias: "외부", Name: "IsTrue"}, Args: []ast.DoArg{{Name: "value", Kind: ast.CtxArg, Value: "flag"}}, Line: 16}},
		Cases:   []ast.Case{{Name: "사안", Requires: []ast.Require{{Field: "name", Line: 17}}}},
		Provides: []ast.Endpoint{{Name: "Do", Requires: []ast.Require{{Field: "title", Line: 18}}, Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Find"}, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "request", Sub: "id"}}, Line: 19},
		}}},
	}}
	var parts []string
	for _, r := range d.references() {
		parts = append(parts, r.Site+":"+r.Owner+":"+strings.Join(r.Steps, "."))
	}
	want := "rule:규칙:flag requires:사안:name requires:Do:title argument:모델.Find:request.id"
	if s := strings.Join(parts, " "); s != want {
		t.Errorf("got %q, want %q", s, want)
	}
}
