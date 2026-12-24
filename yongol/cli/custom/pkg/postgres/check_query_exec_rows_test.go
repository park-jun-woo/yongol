//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkQueryExecRows — :exec에 SELECT나 RETURNING이면 MOV-004, RETURNING 없는 DML·INSERT ... SELECT·:one은 두는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckQueryExecRows(t *testing.T) {
	ret := []schema.ResultColumn{{Expr: "id"}}
	cases := []struct {
		cmd  schema.QueryCmd
		stmt schema.QueryStmt
		want int
	}{
		{schema.CmdExec, schema.QueryStmt{Kind: schema.StmtSelect, Columns: ret}, 1},
		{schema.CmdExec, schema.QueryStmt{Kind: schema.StmtInsert, Columns: ret}, 1},
		{schema.CmdExec, schema.QueryStmt{Kind: schema.StmtDelete, Columns: ret}, 1},
		{schema.CmdExec, schema.QueryStmt{Kind: schema.StmtInsert}, 0},
		{schema.CmdExec, schema.QueryStmt{Kind: schema.StmtUpdate}, 0},
		{schema.CmdOne, schema.QueryStmt{Kind: schema.StmtInsert, Columns: ret}, 0},
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtSelect, Columns: ret}, 0},
	}
	for _, c := range cases {
		got := checkQueryExecRows(schema.Query{Name: "UserTouch", Cmd: c.cmd, Stmt: c.stmt})
		if len(got) != c.want || c.want == 1 && got[0].Code != schema.CodeQueryExecRows {
			t.Errorf("%s %+v: %v", c.cmd, c.stmt, got)
		}
	}
}
