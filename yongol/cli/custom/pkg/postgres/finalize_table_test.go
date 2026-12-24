//ff:func feature=postgres type=test control=sequence
//ff:what finalizeTable — 열 중복, 기본키(NOT NULL·없는 열), 키가 가리키는 열 진단을 그 순서로 모은다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFinalizeTable(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: line, Col: 1} }
	tbl := &schema.Table{Name: "t", Pos: p(1), PrimaryKey: []string{"id", "pk_gone"},
		Columns:     []schema.Column{{Name: "id", Pos: p(2)}, {Name: "id", Pos: p(3), NotNull: true}},
		ForeignKeys: []schema.ForeignKey{{Columns: []string{"fk_gone"}, Pos: p(4)}},
	}
	got := finalizeTable(tbl)
	want := []diagnostic.Diagnostic{
		{Pos: p(3), Code: schema.CodeDuplicateColumn, Message: "column id is already defined in table t"},
		{Pos: p(1), Code: schema.CodeUnknownColumn, Message: "PRIMARY KEY column pk_gone is not a column of table t"},
		{Pos: p(4), Code: schema.CodeUnknownColumn, Message: "FOREIGN KEY column fk_gone is not a column of table t"},
	}
	if len(got) != 3 || !diagnostic.Equal(got[0], filledDiag(want[0])) || !diagnostic.Equal(got[1], filledDiag(want[1])) || !diagnostic.Equal(got[2], filledDiag(want[2])) {
		t.Fatalf("diags = %+v", got)
	}
	if !tbl.Columns[0].NotNull {
		t.Error("primary key column id not marked NOT NULL")
	}
	clean := &schema.Table{Name: "c", PrimaryKey: []string{"id"}, Columns: []schema.Column{{Name: "id"}}}
	if got := finalizeTable(clean); len(got) != 0 || !clean.Columns[0].NotNull {
		t.Errorf("clean table: diags=%v notnull=%v", got, clean.Columns[0].NotNull)
	}
}
