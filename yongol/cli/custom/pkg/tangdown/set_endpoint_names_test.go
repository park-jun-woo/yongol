//ff:func feature=tangdown type=test control=sequence
//ff:what Set.endpointNames — 파싱된 흐름 문서의 업무 이름만 경로·원문 순서로 한 번씩 모으는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestSetEndpointNames(t *testing.T) {
	s := &Set{Docs: []*Document{
		{Path: "services/a/Broken.md", Kind: KindFlow},
		{Path: "services/a/Op.md", Kind: KindFlow, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op"}}}},
		{Path: "services/b/Op.md", Kind: KindFlow, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op"}, {Name: "Two"}}}},
		{Path: "services/things.md", Kind: KindResource, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Res"}}}},
	}}
	if got := s.endpointNames(); !reflect.DeepEqual(got, []string{"Op", "Two"}) {
		t.Errorf("got %v", got)
	}
}
