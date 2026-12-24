//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what callMismatches — 꼴이 안 맞는 인자마다 진단, 맞거나 판정 못 하는 인자·안 맞는 이름·$N 쿼리·인자 수가 틀린 단일 매개변수 쿼리는 건너뜀
package tgmo

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCallMismatches(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/posts.sql", []byte("CREATE TABLE posts (\n    id BIGINT PRIMARY KEY,\n    title TEXT NOT NULL,\n    meta JSONB NOT NULL\n);\n"))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/post/posts.sql", "-- name: PostTwo :one\nSELECT * FROM posts WHERE id = @id AND title = @title;\n"+
		"-- name: PostOne :one\nSELECT * FROM posts WHERE id = @id;\n"+
		"-- name: PostNum :one\nSELECT * FROM posts WHERE id = $1 AND title = @title;\n")
	in := &input{Tables: map[*schema.Query][]schema.Table{}}
	for i := range qs {
		in.Tables[&qs[i]] = tables
	}
	str := func(name, v string) ast.DoArg {
		return ast.DoArg{Name: name, Kind: ast.StringArg, Value: v, ValueSpan: ast.Span{Line: 7, Col: 20}}
	}
	num := func(name, v string) ast.DoArg { return ast.DoArg{Name: name, Kind: ast.NumberArg, Value: v} }
	at := func(q int, args ...ast.DoArg) call {
		c := testCall(qs[q].Cmd, nil)
		c.Exec.Func.Name, c.Query, c.Exec.Args = qs[q].Name, &qs[q], args
		return c
	}
	fire := callMismatches("f.md", at(0, str("id", "7"), num("title", "3")), nil, in)
	if len(fire) != 2 || fire[0].Pos.Line != 7 || fire[0].Pos.Col != 20 || fire[1].Pos.Col != 4 ||
		!strings.Contains(fire[0].Message, `is "7" (string), but parameter id of query PostTwo takes integer`) ||
		!strings.Contains(fire[1].Message, "is 3 (integer), but parameter title of query PostTwo takes text") {
		t.Fatalf("fire: %+v", fire)
	}
	for name, c := range map[string]call{
		"fit":           at(0, num("id", "7"), str("title", "x"), ast.DoArg{Name: "x", Kind: ast.NullArg}),
		"not judged":    at(0, num("id", "7.5"), ast.DoArg{Name: "title", Kind: ast.CtxArg, Value: "message", Sub: "text"}),
		"no parameter":  at(0, num("id", "7"), str("body", "x"), num("other", "1")),
		"one parameter": at(1, str("id", "7"), str("title", "x")),
		"$N":            at(2, num("title", "1")),
	} {
		if got := callMismatches("f.md", c, nil, in); got != nil {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if got := callMismatches("f.md", at(1, str("post", "7")), nil, in); len(got) != 1 || !strings.Contains(got[0].Message, "argument post of 모델.PostOne") {
		t.Errorf("one parameter, one argument: %+v", got)
	}
}
