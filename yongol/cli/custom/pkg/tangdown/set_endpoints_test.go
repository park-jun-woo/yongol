//ff:func feature=tangdown type=test control=sequence
//ff:what Set.endpoints — 파싱된 흐름 문서의 업무만 이름별 모든 곳(경로, 위치)으로 모으는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetEndpoints(t *testing.T) {
	src := []byte("a\nb\n")
	s := &Set{Docs: []*Document{
		{Path: "services/a/Broken.md", Kind: KindFlow},
		{Path: "services/a/Op.md", Kind: KindFlow, Source: src, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op", Line: 2}}}},
		{Path: "services/b/Op.md", Kind: KindFlow, Source: src, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op", Line: 1}, {Name: "Two", Line: 1}}}},
		{Path: "services/things.md", Kind: KindResource, Source: src, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Res", Line: 1}}}},
	}}
	want := map[string][]endpointRef{
		"Op":  {{Doc: s.Docs[1], Path: "services/a/Op.md", Pos: diagnostic.Pos{File: "services/a/Op.md", Line: 2, Col: 1}}, {Doc: s.Docs[2], Path: "services/b/Op.md", Pos: diagnostic.Pos{File: "services/b/Op.md", Line: 1, Col: 1}}},
		"Two": {{Doc: s.Docs[2], Path: "services/b/Op.md", Pos: diagnostic.Pos{File: "services/b/Op.md", Line: 1, Col: 1}}},
	}
	if got := s.endpoints(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
