//ff:func feature=tgmo type=test control=sequence
//ff:what argNames — 인자 이름의 squash 집합
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgNames(t *testing.T) {
	got := argNames(ast.Exec{Args: []ast.DoArg{{Name: "user-id"}, {Name: "id"}}})
	if len(got) != 2 || !got["userid"] || !got["id"] {
		t.Fatalf("names: %v", got)
	}
}
