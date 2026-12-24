//ff:func feature=tangdown type=test control=sequence
//ff:what Document.seePath — 선언된 별칭은 참조 경로를, 없는 별칭은 false를 주는지 본다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentSeePath(t *testing.T) {
	d := &Document{AST: &ast.Document{Sees: []ast.See{
		{Alias: "모델", Package: "yongol/model"},
		{Alias: "외부", Package: "pkg/ext"},
	}}}
	if p, ok := d.seePath("외부"); !ok || p != "pkg/ext" {
		t.Errorf("외부: got %q %v", p, ok)
	}
	if p, ok := d.seePath("없음"); ok || p != "" {
		t.Errorf("없음: got %q %v", p, ok)
	}
}
