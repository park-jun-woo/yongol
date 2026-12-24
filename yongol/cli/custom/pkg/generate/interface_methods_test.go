//ff:func feature=generate type=test control=sequence
//ff:what interfaceMethods 시험 — 메서드 이름 순서, 끼운 인터페이스는 건너뜀
package generate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestInterfaceMethods(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\ntype I interface {\n\tfmt.Stringer\n\tB()\n\tA(x int) error\n}\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	it := f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.InterfaceType)
	if got := interfaceMethods(it); !slices.Equal(got, []string{"B", "A"}) {
		t.Errorf("got %v", got)
	}
}
