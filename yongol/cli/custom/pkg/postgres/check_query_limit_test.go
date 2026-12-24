//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkQueryLimit — LIMIT도 +no-pagination도 없는 :many SELECT만 MOL-001(lint)로 진단하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckQueryLimit(t *testing.T) {
	mark := []schema.Comment{{Text: "-- +no-pagination"}}
	cases := []struct {
		cmd      schema.QueryCmd
		stmt     schema.QueryStmt
		comments []schema.Comment
		want     int
	}{
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtSelect}, nil, 1},
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtSelect}, []schema.Comment{{Text: "-- list all"}}, 1},
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtSelect, Limit: true}, nil, 0},
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtSelect}, mark, 0},
		{schema.CmdMany, schema.QueryStmt{Kind: schema.StmtDelete}, nil, 0},
		{schema.CmdOne, schema.QueryStmt{Kind: schema.StmtSelect}, nil, 0},
	}
	for _, c := range cases {
		got := checkQueryLimit(schema.Query{Name: "UserList", Cmd: c.cmd, Stmt: c.stmt, Comments: c.comments})
		if len(got) != c.want || c.want == 1 && (got[0].Code != schema.CodeQueryNoLimit || got[0].Level != diagnostic.LevelLint) {
			t.Errorf("%s %+v %v: %v", c.cmd, c.stmt, c.comments, got)
		}
	}
}
