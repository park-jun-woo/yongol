//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what CheckFuncs — 사용자 코드 별칭만 보고, 없는 패키지는 참조 줄, 같은 패키지는 한 번만 Funcs와 맞춰 YGV-034를 낸다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckFuncs(t *testing.T) {
	d := &Document{Path: "services/a/Op.md", Kind: KindFlow, Source: []byte("1\n2\n3\n4\n5\n6\n7\n8\n"), AST: &ast.Document{
		Subject: "Op",
		Sees: []ast.See{
			{Alias: "외부", Package: "pkg/ext", Line: 1},
			{Alias: "없음", Package: "internal/missing", Line: 2},
			{Alias: "결제", Package: "internal/pay", Line: 3},
			{Alias: "결제2", Package: "internal/pay", Line: 4},
		},
		Rules: []ast.InlineRule{
			{Name: "ok", Using: &ast.Ref{Alias: "결제", Name: "Paid"}, Line: 6},
			{Name: "bad", Using: &ast.Ref{Alias: "결제2", Name: "Ghost"}, Line: 7},
			{Name: "ext", Using: &ast.Ref{Alias: "외부", Name: "Ghost"}, Line: 8},
		},
	}}
	s := &Set{Docs: []*Document{{Path: "services/a/Broken.md", Kind: KindFlow}, d}}
	pkgs := []custom.Package{{Path: "internal/pay", Funcs: []custom.Func{{Name: "Paid", Kind: custom.KindRule}}}}
	got := CheckFuncs(s, pkgs)
	want := []struct {
		line int
		msg  string
	}{
		{2, `user code package internal/missing of "없음" does not exist under specs/internal`},
		{7, "결제2.Ghost is not in the Funcs registry of internal/pay, so TANGDOWN cannot call it"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d diags %v", len(got), got)
	}
	for i, w := range want {
		if got[i].Pos != (diagnostic.Pos{File: d.Path, Line: w.line, Col: 1}) || got[i].Message != w.msg || got[i].Code != CodeFuncs || got[i].Level != diagnostic.LevelCheck || got[i].Advice == "" {
			t.Errorf("diag %d = %+v, want line %d %q", i, got[i], w.line, w.msg)
		}
	}
	if got := CheckFuncs(&Set{}, nil); got != nil {
		t.Errorf("empty set = %v", got)
	}
}
