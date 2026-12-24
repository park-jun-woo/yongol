//ff:func feature=tgpg type=test control=sequence
//ff:what resourceSubjects — 파싱된 자원 문서의 주제를 주제 이름 위치로, 흐름·파싱 실패 문서는 아님
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestResourceSubjects(t *testing.T) {
	d := parseDoc(t, "services/posts.md", resourceDoc("posts", "posts", "public", "a", "b"))
	lineOnly := &tangdown.Document{Path: "services/logs.md", Kind: tangdown.KindResource, AST: &ast.Document{Subject: "logs", SubjectSpan: ast.Span{Line: 4}}}
	set := &tangdown.Set{Docs: []*tangdown.Document{d, lineOnly, {Path: "services/bad.md", Kind: tangdown.KindResource}, {Path: "services/p/X.md", Kind: tangdown.KindFlow, AST: &ast.Document{Subject: "X"}}}}
	got := resourceSubjects(set)
	if len(got) != 2 || got[0].Name != "posts" || got[0].Pos.File != "services/posts.md" || got[0].Pos.Line != 4 || got[0].Pos.Col == 0 {
		t.Fatalf("subjects: %+v", got)
	}
	if got[1].Pos.Line != 4 || got[1].Pos.Col != 0 {
		t.Fatalf("line only: %+v", got[1])
	}
}
