//ff:func feature=mopg type=test control=sequence
//ff:what MOPGL-002 — 쿼리가 부르지 않는 테이블만, CREATE TABLE 위치로. @archived·@func-managed는 면제
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMopgl002UnusedTable(t *testing.T) {
	at := diagnostic.Pos{File: "dbs/main/b.sql", Line: 1, Col: 1}
	db := database{Name: "main", Tables: []schema.Table{{Name: "a"}, {Name: "b", Pos: at}, {Name: "c", Archived: true}, {Name: "d", FuncManaged: true}}, Queries: []schema.Query{{Tables: []schema.TableRef{{Name: "a"}}}}}
	got := mopgl002UnusedTable(&input{DBs: []database{db}})
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "table public.b of database main is named by no model query" {
		t.Fatalf("fire: %+v", got)
	}
	db.Tables = db.Tables[:1]
	if got := mopgl002UnusedTable(&input{DBs: []database{db}}); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
