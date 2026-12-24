//ff:func feature=postgres type=test control=sequence
//ff:what checkInserts — @sentinel 없는 INSERT는 PGV-007, ON CONFLICT DO NOTHING 없는 @sentinel INSERT는 PGV-008, 둘 다 갖춘 INSERT는 진단이 없는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckInserts(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: line, Col: 1} }
	good := &schema.Table{Name: "plans", Inserts: []schema.Insert{{Pos: p(5), Sentinel: true, IgnoreConflicts: true}}}
	if got := checkInserts(good); got != nil {
		t.Errorf("good: %v", got)
	}
	bad := &schema.Table{Name: "plans", Inserts: []schema.Insert{
		{Pos: p(5), IgnoreConflicts: true},
		{Pos: p(7), Sentinel: true},
		{Pos: p(9)},
	}}
	want := filledDiags([]diagnostic.Diagnostic{
		{Pos: p(5), Code: schema.CodeInsertNoSentinel, Message: "INSERT into plans is not marked -- @sentinel; the DDL holds only sentinel rows"},
		{Pos: p(7), Code: schema.CodeSentinelNoConflict, Message: "@sentinel INSERT into plans has no ON CONFLICT DO NOTHING"},
		{Pos: p(9), Code: schema.CodeInsertNoSentinel, Message: "INSERT into plans is not marked -- @sentinel; the DDL holds only sentinel rows"},
	})
	if got := checkInserts(bad); !equalDiags(got, want) {
		t.Errorf("bad: %v", got)
	}
}
