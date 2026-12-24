//ff:func feature=oatg type=test control=sequence
//ff:what argNamed — 이름이 같은 인자, 없으면 거짓
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgNamed(t *testing.T) {
	args := []ast.DoArg{{Name: "a", Value: "1"}, {Name: "b", Value: "2"}}
	if a, ok := argNamed(args, "b"); !ok || a.Value != "2" {
		t.Fatalf("%+v", a)
	}
	if _, ok := argNamed(args, "c"); ok {
		t.Fatal("c")
	}
}
