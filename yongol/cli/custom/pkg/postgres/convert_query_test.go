//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertQuery — name 없음·name 오류·쿼리 아닌 문장은 쿼리를 만들지 않고 진단하며, 쿼리는 이름·원문·주석·매개변수·테이블·WITH·주 문장을 채운다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertQuery(t *testing.T) {
	cases := []struct {
		sql, prev string
		ok        bool
		diags     []string
	}{
		{"SELECT 1;", "", false, []string{"1:1 MOP-003 statement has no \"-- name: <Name> :<kind>\" comment: sqlc skips it"}},
		{"SELECT 1;", "Prev", false, []string{"1:1 MOP-003 statement after query Prev has no \"-- name: <Name> :<kind>\" comment: a name covers one statement, and sqlc skips this one"}},
		{"  -- name: A :one\nSELECT 1;", "", false, []string{"1:3 MOP-004 sqlc reads a name comment only at the very start of a line; this one is ignored"}},
		{"-- name: A :one\nCREATE TABLE t (id int);", "", false, []string{"2:1 MOP-006 unsupported statement CreateStmt: a sqlc query file may only hold SELECT, INSERT, UPDATE and DELETE (DDL belongs in the schema files)"}},
		{"-- name: A :one\nSELECT 1;", "", true, nil},
	}
	for _, c := range cases {
		qf, stmts := testQueryFile(t, c.sql)
		_, ok := convertQuery(qf, stmts[0], c.prev)
		if d := diagLines(qf.diags); ok != c.ok || len(d) != len(c.diags) || (len(d) > 0 && d[0] != c.diags[0]) {
			t.Errorf("%q: ok=%v diags=%q", c.sql, ok, d)
		}
	}

	sql := "-- name: Upd :one\n-- +allow-truncate\nWITH x AS (SELECT id FROM a)\nUPDATE app.t AS tt SET v = @v /* why */ FROM x WHERE tt.id = x.id RETURNING tt.*;"
	qf, stmts := testQueryFile(t, sql)
	q, ok := convertQuery(qf, stmts[0], "")
	if !ok || q.Name != "Upd" || q.Cmd != schema.CmdOne || q.Pos != (diagnostic.Pos{File: "t.sql", Line: 1, Col: 1}) {
		t.Fatalf("query = %+v", q)
	}
	if q.SQL != sql[37:len(sql)-1] || q.Stmt.Pos != (diagnostic.Pos{File: "t.sql", Line: 3, Col: 1}) {
		t.Errorf("sql=%q pos=%+v", q.SQL, q.Stmt.Pos)
	}
	if len(q.Comments) != 2 || q.Comments[0].Text != "-- +allow-truncate" || q.Comments[1].Text != "/* why */" {
		t.Errorf("comments = %+v", q.Comments)
	}
	if len(q.Params) != 1 || q.Params[0].Name != "v" || len(q.Tables) != 3 || q.Tables[1].Schema != "app" || q.Tables[1].Alias != "tt" {
		t.Errorf("params=%+v tables=%+v", q.Params, q.Tables)
	}
	if len(q.With) != 1 || q.With[0].Name != "x" || q.Stmt.Kind != schema.StmtUpdate || !q.Stmt.Where || q.Stmt.Target.Name != "t" || !q.Stmt.Columns[0].Star {
		t.Errorf("with=%+v stmt=%+v", q.With, q.Stmt)
	}
}
