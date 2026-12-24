//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what checkQueryWhere — WHERE 없는 UPDATE·DELETE만 MOV-002로 진단하고 WHERE 있는 것과 SELECT·INSERT는 두는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckQueryWhere(t *testing.T) {
	cases := []struct {
		stmt schema.QueryStmt
		want int
	}{
		{schema.QueryStmt{Kind: schema.StmtDelete}, 1},
		{schema.QueryStmt{Kind: schema.StmtUpdate}, 1},
		{schema.QueryStmt{Kind: schema.StmtDelete, Where: true}, 0},
		{schema.QueryStmt{Kind: schema.StmtUpdate, Where: true}, 0},
		{schema.QueryStmt{Kind: schema.StmtSelect}, 0},
		{schema.QueryStmt{Kind: schema.StmtInsert}, 0},
	}
	for _, c := range cases {
		got := checkQueryWhere(schema.Query{Name: "SessionClear", Stmt: c.stmt})
		if len(got) != c.want || c.want == 1 && got[0].Code != schema.CodeQueryNoWhere {
			t.Errorf("%+v: %v", c.stmt, got)
		}
	}
}
