//ff:func feature=postgres type=test control=sequence
//ff:what duplicateColumns — 앞서 쓴 이름을 다시 쓴 열마다 그 열 위치에 PGV-004 진단을 낸다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDuplicateColumns(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "u.sql", Line: line, Col: 3} }
	uniq := &schema.Table{Name: "users", Columns: []schema.Column{{Name: "id", Pos: p(2)}, {Name: "email", Pos: p(3)}}}
	if got := duplicateColumns(uniq); got != nil {
		t.Errorf("unique columns: %v", got)
	}
	dup := &schema.Table{Name: "users", Columns: []schema.Column{
		{Name: "id", Pos: p(2)}, {Name: "email", Pos: p(3)}, {Name: "id", Pos: p(4)}, {Name: "id", Pos: p(5)},
	}}
	got := duplicateColumns(dup)
	if len(got) != 2 {
		t.Fatalf("diags = %v", got)
	}
	want := diagnostic.Diagnostic{Pos: p(4), Code: schema.CodeDuplicateColumn, Message: "column id is already defined in table users"}
	if !diagnostic.Equal(got[0], filledDiag(want)) || got[1].Pos != p(5) {
		t.Errorf("diags = %+v", got)
	}
}
