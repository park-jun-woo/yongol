//ff:func feature=tgmo type=test control=sequence
//ff:what docBodies — 업무 본문 다음 내부 본문 순, 본문마다 따로
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocBodies(t *testing.T) {
	doc := &ast.Document{Provides: []ast.Endpoint{{Execs: []ast.Exec{{Line: 1}, {Line: 2}}}}, Internals: []ast.Internal{{Execs: []ast.Exec{{Line: 3}}}}}
	got := docBodies(doc)
	if len(got) != 2 || len(got[0]) != 2 || got[0][1].Line != 2 || got[1][0].Line != 3 {
		t.Fatalf("bodies: %+v", got)
	}
}
