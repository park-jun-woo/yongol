//ff:func feature=oatg type=test control=sequence
//ff:what argKeys — 인자 이름을 순서대로 키로, 이름 위치(없으면 문 위치)와 함께
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgKeys(t *testing.T) {
	args := []ast.DoArg{{Name: "a", NameSpan: ast.Span{Line: 2, Col: 7}}, {Name: "b"}}
	got := argKeys("f.md", args, ast.Exec{Line: 2, Col: 6})
	if len(got) != 2 || got[0].Name != "a" || got[0].Arg.Name != "a" || got[0].Pos.Col != 7 || got[1].Name != "b" || got[1].Pos.Col != 6 || got[1].Pos.File != "f.md" {
		t.Fatalf("%+v", got)
	}
	if argKeys("f.md", nil, ast.Exec{}) != nil {
		t.Fatal("none")
	}
}
