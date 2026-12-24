//ff:func feature=mopg type=test control=sequence
//ff:what unknownTables — DDL에 없는 테이블 참조만, 그 위치로. WITH 멤버·카탈로그·있는 테이블은 아님
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUnknownTables(t *testing.T) {
	at := diagnostic.Pos{File: "q.sql", Line: 3, Col: 7}
	db := database{Name: "main", Tables: []schema.Table{{Schema: "public", Name: "posts"}}}
	q := schema.Query{Name: "Q", With: []schema.CTE{{Name: "recent"}}, Tables: []schema.TableRef{{Name: "posts"}, {Name: "recent"}, {Name: "pg_class"}, {Name: "post", Pos: at}}}
	got := unknownTables(db, q)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "query Q names table public.post, which the DDL of database main does not create" {
		t.Fatalf("fire: %+v", got)
	}
	q.Tables = q.Tables[:3]
	if got := unknownTables(db, q); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
