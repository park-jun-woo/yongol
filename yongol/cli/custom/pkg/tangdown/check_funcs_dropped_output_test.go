//ff:func feature=tangdown type=test control=sequence
//ff:what CheckFuncs YGL-005 — out:이 있는 사용자 코드 do를 출력 없이 부르면 lint, 출력이 있거나 out:이 없거나 Usage를 모르면 두는지
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckFuncsDroppedOutput(t *testing.T) {
	do := func(name string, line int, outs ...ast.DoOutput) ast.Exec {
		return ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "결제", Name: name}, Outputs: outs, Line: line}
	}
	d := &Document{Path: "services/a/Op.md", Kind: KindFlow, Source: []byte("1\n2\n3\n4\n5\n6\n"), AST: &ast.Document{
		Subject: "Op",
		Sees:    []ast.See{{Alias: "결제", Package: "internal/pay", Line: 1}},
		Provides: []ast.Endpoint{{Name: "Op", Execs: []ast.Exec{
			do("Charge", 2),
			do("Charge", 3, ast.DoOutput{Key: "receipt", Name: "receipt"}),
			do("Notify", 4),
			do("Legacy", 5),
		}}},
	}}
	pkgs := []custom.Package{{Path: "internal/pay", Funcs: []custom.Func{
		{Name: "Charge", Kind: custom.KindDo, In: []string{}, Out: []string{"receipt"}, UsageKnown: true},
		{Name: "Notify", Kind: custom.KindDo, UsageKnown: true},
		{Name: "Legacy", Kind: custom.KindDo, Out: []string{"x"}},
	}}}
	got := CheckFuncs(&Set{Docs: []*Document{d}}, pkgs)
	if len(got) != 1 || got[0].Code != CodeDroppedOutput || got[0].Level != diagnostic.LevelLint || got[0].Pos.Line != 2 {
		t.Errorf("got %v", got)
	}
}
