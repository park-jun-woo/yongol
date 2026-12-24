//ff:func feature=postgres type=test control=sequence
//ff:what ParseQueryFile — 파일 하나를 쿼리로 바꾸고 위치에 path를 쓰며 진단을 위치 순으로 정렬한다(문법 오류·빈 파일 포함)
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseQueryFile(t *testing.T) {
	sql := "-- name: GetUser :one\nSELECT id, email AS mail FROM users WHERE id = @id;\n\n" +
		"SELECT 1;\n" +
		"-- name: GetUser :many\nSELECT * FROM users LIMIT sqlc.arg(n);\n"
	queries, diags := ParseQueryFile("models/user/users.sql", []byte(sql))
	if len(queries) != 1 || queries[0].Name != "GetUser" || queries[0].Cmd != schema.CmdOne {
		t.Fatalf("queries = %+v", queries)
	}
	q := queries[0]
	if q.Pos != (diagnostic.Pos{File: "models/user/users.sql", Line: 1, Col: 1}) || q.SQL != "SELECT id, email AS mail FROM users WHERE id = @id" {
		t.Errorf("query pos=%+v sql=%q", q.Pos, q.SQL)
	}
	if len(q.Params) != 1 || q.Params[0] != (schema.QueryParam{Style: schema.ParamAt, Name: "id", Text: "@id", Pos: diagnostic.Pos{File: "models/user/users.sql", Line: 2, Col: 48}}) {
		t.Errorf("params = %+v", q.Params)
	}
	if c := q.Stmt.Columns; len(c) != 2 || c[1].Expr != "email" || c[1].Alias != "mail" || c[1].Column != "email" {
		t.Errorf("columns = %+v", c)
	}
	want := []string{
		"4:1 MOP-003 statement after query GetUser has no \"-- name: <Name> :<kind>\" comment: a name covers one statement, and sqlc skips this one",
		"5:1 MOV-001 query GetUser is already defined at models/user/users.sql:1:1",
	}
	if d := diagLines(diags); len(d) != 2 || d[0] != want[0] || d[1] != want[1] {
		t.Errorf("diags = %q", d)
	}

	// A syntax error makes the whole file one diagnostic and no queries.
	queries, diags = ParseQueryFile("bad.sql", []byte("-- name: A :one\nSELECT FROM WHERE;\n"))
	if len(queries) != 0 || len(diags) != 1 || diags[0].Code != schema.CodeQuerySyntax || diags[0].Line != 2 {
		t.Errorf("syntax error: queries=%v diags=%v", queries, diags)
	}

	// Empty input: nothing.
	queries, diags = ParseQueryFile("empty.sql", nil)
	if len(queries) != 0 || len(diags) != 0 {
		t.Errorf("empty: queries=%v diags=%v", queries, diags)
	}
}
