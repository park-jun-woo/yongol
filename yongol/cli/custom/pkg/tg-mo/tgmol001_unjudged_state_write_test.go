//ff:func feature=tgmo type=test control=sequence
//ff:what TGMOL-001 — 상태 열을 SET하는 model do는 그 테이블 전이를 판정하지 않은 문서에서만; undo·쿼리 없음·상태 열 모름·다른 열은 아님
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestStateUpdatesGuardedIndividually(t *testing.T) {
	for _, tc := range []struct {
		second string
		want   int
	}{
		{"status='open'", 0}, {"id=1", 1},
	} {
		sql := "-- name: Close :exec\nWITH u AS (UPDATE posts SET status = 'ended' WHERE status = 'open' RETURNING id) UPDATE posts SET status = 'ended' WHERE " + tc.second + ";\n"
		qs := parseQueries(t, "dbs/main/models/post/posts.sql", sql)
		c := call{Exec: ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Close"}}, Query: &qs[0]}
		in := &input{StateColumns: map[string]string{"posts": "status"}, Transitions: map[string]bool{transitionKey("posts", "open → ended"): true}, Docs: []document{{Calls: []call{c}}}}
		if got := tgmol001UnjudgedStateWrite(in); len(got) != tc.want {
			t.Errorf("second guard %s: %v", tc.second, got)
		}
	}
}

func TestTgmol001UnjudgedStateWrite(t *testing.T) {
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostHide :exec\nUPDATE posts SET status = 'hidden' WHERE id = @id;\n"+
		"-- name: PostRename :exec\nUPDATE posts SET title = @title WHERE id = @id;\n")
	hide := call{Exec: ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "PostHide"}}, Query: &qs[0]}
	rename := call{Exec: ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "PostRename"}}, Query: &qs[1]}
	undo := hide
	undo.Exec.Kind = ast.UndoExec
	in := &input{StateColumns: map[string]string{"posts": "status", "users": ""}, Docs: []document{
		{Path: "services/post/Hide.md", Calls: []call{hide, rename, undo, {Exec: hide.Exec}}},
		{Path: "services/post/Publish.md", Calls: []call{hide}, Judged: map[string]bool{"posts": true}},
	}}
	got := tgmol001UnjudgedStateWrite(in)
	if len(got) != 1 || got[0].Pos.File != "services/post/Hide.md" {
		t.Fatalf("got %+v", got)
	}
}
