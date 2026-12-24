//ff:func feature=mopg type=test control=sequence
//ff:what sensitiveStars — 주 문장 *가 @sensitive 열 있는 DDL 테이블을 덮을 때만, * 위치로. 열 목록·WITH 멤버·DDL 밖·민감 열 없는 테이블은 아님
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSensitiveStars(t *testing.T) {
	at := diagnostic.Pos{File: "q.sql", Line: 2, Col: 8}
	db := database{Tables: []schema.Table{{Name: "users", Columns: []schema.Column{{Name: "id"}, {Name: "pw", Sensitive: true}}}, {Name: "posts", Columns: []schema.Column{{Name: "id"}}}}}
	q := schema.Query{Name: "Q", With: []schema.CTE{{Name: "r"}}}
	q.Stmt = schema.QueryStmt{From: []schema.TableRef{{Name: "users"}, {Name: "posts"}, {Name: "r"}, {Name: "gone"}}, Columns: []schema.ResultColumn{{Column: "id"}, {Star: true, Expr: "*", Pos: at}}}
	got := sensitiveStars(db, q)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "query Q returns *, which takes in the @sensitive columns of public.users: pw" {
		t.Fatalf("fire: %+v", got)
	}
	q.Stmt.From = q.Stmt.From[1:]
	if got := sensitiveStars(db, q); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
