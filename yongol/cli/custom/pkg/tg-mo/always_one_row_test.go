//ff:func feature=tgmo type=test control=sequence
//ff:what alwaysOneRow — FROM·WHERE 없는 SELECT, GROUP BY·HAVING 없는 집계 SELECT만
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestAlwaysOneRow(t *testing.T) {
	sel := func(sql string, exprs ...string) *schema.Query {
		q := &schema.Query{SQL: sql, Stmt: schema.QueryStmt{Kind: schema.StmtSelect}}
		for _, e := range exprs {
			q.Stmt.Columns = append(q.Stmt.Columns, schema.ResultColumn{Expr: e})
		}
		return q
	}
	yes := []*schema.Query{
		sel("SELECT count(*) FROM units WHERE building_id = @id", "count(*)"),
		sel("SELECT COALESCE((SELECT email FROM users WHERE email = @e), '')::text AS r", "COALESCE((SELECT email FROM users WHERE email = @e), '')::text"),
	}
	no := []*schema.Query{
		sel("SELECT * FROM posts WHERE id = @id", "*"),
		sel("SELECT kind, count(*) FROM posts GROUP BY kind", "kind", "count(*)"),
		sel("SELECT count(*) FROM posts HAVING count(*) > 1", "count(*)"),
		sel("SELECT 1 WHERE @x", "1"),
		{SQL: "DELETE FROM posts WHERE id = @id RETURNING count", Stmt: schema.QueryStmt{Kind: schema.StmtDelete, Columns: []schema.ResultColumn{{Expr: "count"}}}},
	}
	for i, q := range yes {
		if !alwaysOneRow(q) {
			t.Errorf("yes %d", i)
		}
	}
	for i, q := range no {
		if alwaysOneRow(q) {
			t.Errorf("no %d", i)
		}
	}
}
