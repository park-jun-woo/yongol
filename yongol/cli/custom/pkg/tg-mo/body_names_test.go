//ff:func feature=tgmo type=test control=sequence
//ff:what bodyNames — 업무 본문 이름 다음 내부 본문마다 빈 값(docBodies와 같은 순서), 본문이 없으면 nil
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestBodyNames(t *testing.T) {
	if got := bodyNames(&ast.Document{}); got != nil {
		t.Fatalf("empty: %v", got)
	}
	doc := &ast.Document{
		Provides:  []ast.Endpoint{{Name: "GetPost", Execs: []ast.Exec{{Line: 1}}}, {Name: "ListPosts"}},
		Internals: []ast.Internal{{Execs: []ast.Exec{{Line: 3}}}},
	}
	got := bodyNames(doc)
	if len(got) != 3 || got[0] != "GetPost" || got[1] != "ListPosts" || got[2] != "" {
		t.Fatalf("names: %q", got)
	}
	if len(got) != len(docBodies(doc)) {
		t.Fatalf("names %d, bodies %d", len(got), len(docBodies(doc)))
	}
}
