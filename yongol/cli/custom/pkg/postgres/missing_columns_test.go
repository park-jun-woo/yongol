//ff:func feature=postgres type=test control=sequence
//ff:what missingColumns — 테이블에 없는 이름마다 주어진 위치에 PGV-002 진단을 낸다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMissingColumns(t *testing.T) {
	tbl := &schema.Table{Name: "orders", Columns: []schema.Column{{Name: "id"}, {Name: "buyer_id"}}}
	pos := diagnostic.Pos{File: "o.sql", Line: 4, Col: 3}
	if got := missingColumns(tbl, []string{"id", "buyer_id"}, pos, "index"); got != nil {
		t.Errorf("all present: %v", got)
	}
	got := missingColumns(tbl, []string{"nope", "id", "gone"}, pos, "FOREIGN KEY")
	if len(got) != 2 {
		t.Fatalf("diags = %v", got)
	}
	want := diagnostic.Diagnostic{Pos: pos, Code: schema.CodeUnknownColumn, Message: "FOREIGN KEY column nope is not a column of table orders"}
	if !diagnostic.Equal(got[0], filledDiag(want)) {
		t.Errorf("diag[0] = %+v", got[0])
	}
	if got[1].Message != "FOREIGN KEY column gone is not a column of table orders" || got[1].Pos != pos {
		t.Errorf("diag[1] = %+v", got[1])
	}
}
