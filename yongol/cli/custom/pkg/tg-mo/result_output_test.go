//ff:func feature=tgmo type=test control=sequence
//ff:what resultOutput — 출력 이름 result인 것만
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestResultOutput(t *testing.T) {
	e := ast.Exec{Outputs: []ast.DoOutput{{Key: "a", Name: "other"}, {Key: "posts", Name: "result"}}}
	if o, ok := resultOutput(e); !ok || o.Key != "posts" {
		t.Fatalf("found: %+v %v", o, ok)
	}
	if _, ok := resultOutput(ast.Exec{}); ok {
		t.Fatal("none")
	}
}
