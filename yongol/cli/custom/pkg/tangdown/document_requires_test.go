//ff:func feature=tangdown type=test control=sequence
//ff:what Document.requires — 사안의 필수다 다음 업무의 필수다, 없으면 빈 목록
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentRequires(t *testing.T) {
	d := &Document{AST: &ast.Document{
		Cases:    []ast.Case{{Requires: []ast.Require{{Field: "a"}}}},
		Provides: []ast.Endpoint{{Requires: []ast.Require{{Field: "b"}, {Field: "c"}}}},
	}}
	if got := d.requires(); len(got) != 3 || got[0].Field != "a" || got[2].Field != "c" {
		t.Errorf("%+v", got)
	}
	if got := (&Document{AST: &ast.Document{}}).requires(); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}
