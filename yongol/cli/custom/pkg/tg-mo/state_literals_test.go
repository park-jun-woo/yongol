//ff:func feature=tgmo type=test control=sequence
//ff:what stateLiterals — 상태 열 매개변수로 가는 문자열 리터럴이 to 집합 밖일 때만, 인자 값 위치로
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestStateLiterals(t *testing.T) {
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostSetStatus :exec\nUPDATE posts SET status = @status WHERE id = @id;\n")
	args := []ast.DoArg{
		{Name: "id", Kind: ast.CtxArg, Value: "posts", Sub: "id"},
		{Name: "status", Kind: ast.StringArg, Value: "hidden", ValueSpan: ast.Span{Line: 7, Col: 30}},
	}
	c := call{Exec: ast.Exec{Func: &ast.Ref{Alias: "모델", Name: "PostSetStatus"}, Args: args, Line: 7}, Query: &qs[0]}
	cols := map[string]string{"posts": "status"}
	got := stateLiterals("services/post/P.md", c, map[string][]string{"posts": {"published", "archived"}}, cols)
	if len(got) != 1 || got[0].Pos.Line != 7 || got[0].Pos.Col != 30 || got[0].Message != `모델.PostSetStatus sets state column status of posts to "hidden", but the operation judges only transitions to ["published" "archived"]` {
		t.Fatalf("fire: %+v", got)
	}
	for _, tos := range []map[string][]string{{"posts": {"archived", "hidden"}}, {"users": {"x"}}} {
		if got := stateLiterals("p", c, tos, cols); got != nil {
			t.Errorf("%v: %+v", tos, got)
		}
	}
	if got := stateLiterals("p", c, map[string][]string{"posts": {"x"}}, map[string]string{}); got != nil {
		t.Errorf("no state column: %+v", got)
	}
	c.Exec.Args[1] = ast.DoArg{Name: "status", Kind: ast.CtxArg, Value: "request", Sub: "status"}
	if got := stateLiterals("p", c, map[string][]string{"posts": {"x"}}, cols); got != nil {
		t.Errorf("context path: %+v", got)
	}
}
