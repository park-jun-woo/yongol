//ff:func feature=postgres type=test control=sequence
//ff:what checkKeyColumns — 외래키·인덱스 열 키·enum CHECK 열 중 없는 열을 각 구성의 위치로 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckKeyColumns(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "o.sql", Line: line, Col: 3} }
	tbl := &schema.Table{Name: "orders", Columns: []schema.Column{{Name: "id"}, {Name: "status"}, {Name: "buyer_id"}},
		ForeignKeys: []schema.ForeignKey{{Columns: []string{"buyer_id"}, Pos: p(2)}, {Columns: []string{"seller_id"}, Pos: p(3)}},
		Indexes: []schema.Index{
			{Parts: []schema.IndexPart{{Column: "status"}, {Source: "lower(note)"}}, Pos: p(4)},
			{Parts: []schema.IndexPart{{Column: "note"}}, Pos: p(5)},
		},
		Checks: []schema.Check{{Expr: "id > 0", Pos: p(6)}, {Column: "status", Pos: p(7)}, {Column: "kind", Pos: p(8)}},
	}
	got := checkKeyColumns(tbl)
	want := []diagnostic.Diagnostic{
		{Pos: p(3), Code: schema.CodeUnknownColumn, Message: "FOREIGN KEY column seller_id is not a column of table orders"},
		{Pos: p(5), Code: schema.CodeUnknownColumn, Message: "index column note is not a column of table orders"},
		{Pos: p(8), Code: schema.CodeUnknownColumn, Message: "CHECK column kind is not a column of table orders"},
	}
	if len(got) != len(want) || !diagnostic.Equal(got[0], filledDiag(want[0])) || !diagnostic.Equal(got[1], filledDiag(want[1])) || !diagnostic.Equal(got[2], filledDiag(want[2])) {
		t.Errorf("diags = %+v", got)
	}
	if got := checkKeyColumns(&schema.Table{Name: "empty"}); got != nil {
		t.Errorf("empty table: %v", got)
	}
}
