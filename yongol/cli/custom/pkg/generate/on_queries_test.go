//ff:func feature=generate type=test control=iteration dimension=1
//ff:what onQueries 시험 — *Queries만 참, 값·다른 타입·선택자는 거짓
package generate

import (
	"go/ast"
	"testing"
)

func TestOnQueries(t *testing.T) {
	if !onQueries(&ast.StarExpr{X: ast.NewIdent("Queries")}) {
		t.Error("*Queries: want true")
	}
	for _, e := range []ast.Expr{ast.NewIdent("Queries"), &ast.StarExpr{X: ast.NewIdent("Other")}, &ast.StarExpr{X: &ast.SelectorExpr{X: ast.NewIdent("x"), Sel: ast.NewIdent("Queries")}}} {
		if onQueries(e) {
			t.Errorf("%#v: want false", e)
		}
	}
}
