//ff:func feature=mopg type=test control=sequence
//ff:what MOPGV-001 — DB마다 자기 DDL에만 댄다
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestMopgv001UnknownTable(t *testing.T) {
	q := schema.Query{Name: "Q", Tables: []schema.TableRef{{Name: "logs"}}}
	in := &input{DBs: []database{
		{Name: "main", Tables: []schema.Table{{Name: "posts"}}, Queries: []schema.Query{q}},
		{Name: "log", Tables: []schema.Table{{Name: "logs"}}, Queries: []schema.Query{q}},
	}}
	got := mopgv001UnknownTable(in)
	if len(got) != 1 || got[0].Message != "query Q names table public.logs, which the DDL of database main does not create" {
		t.Fatalf("fire: %+v", got)
	}
	if got := mopgv001UnknownTable(&input{DBs: in.DBs[1:]}); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
