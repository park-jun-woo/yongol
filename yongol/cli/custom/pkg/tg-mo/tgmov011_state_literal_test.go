//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOV-011 — 전이를 판정한 흐름 문서의 model do만 본다. 전이를 판정하지 않은 문서는 아님
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestTgmov011StateLiteral(t *testing.T) {
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostSetStatus :exec\nUPDATE posts SET status = @status WHERE id = @id;\n")
	c := call{Exec: ast.Exec{Func: &ast.Ref{Alias: "모델", Name: "PostSetStatus"}, Args: []ast.DoArg{{Name: "status", Kind: ast.StringArg, Value: "hidden"}}}, Query: &qs[0]}
	in := &input{StateColumns: map[string]string{"posts": "status"}, Docs: []document{
		{Path: "services/post/Publish.md", Calls: []call{c, {Exec: c.Exec}}, Moves: []tangdown.CheckRef{{Table: "posts", Kind: tangdown.CaseTransition, From: "draft", To: "published"}}},
		{Path: "services/post/Hide.md", Calls: []call{c}},
	}}
	got := tgmov011StateLiteral(in)
	if len(got) != 1 || got[0].Pos.File != "services/post/Publish.md" {
		t.Fatalf("got %+v", got)
	}
}
