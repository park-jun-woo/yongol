//ff:func feature=mopg type=test control=sequence
//ff:what MOPGL-001 — -- +allow-sensitive 쿼리는 건너뛴다
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestMopgl001StarSensitive(t *testing.T) {
	q := schema.Query{Name: "Q", Stmt: schema.QueryStmt{From: []schema.TableRef{{Name: "users"}}, Columns: []schema.ResultColumn{{Star: true, Expr: "*"}}}}
	db := database{Tables: []schema.Table{{Name: "users", Columns: []schema.Column{{Name: "pw", Sensitive: true}}}}, Queries: []schema.Query{q}}
	if got := mopgl001StarSensitive(&input{DBs: []database{db}}); len(got) != 1 {
		t.Fatalf("fire: %+v", got)
	}
	db.Queries[0].Comments = []schema.Comment{{Text: "-- +allow-sensitive"}}
	if got := mopgl001StarSensitive(&input{DBs: []database{db}}); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
