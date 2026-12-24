//ff:func feature=postgres type=test control=sequence
//ff:what markPrimaryKey — 기본키 열을 NOT NULL로 바꾸고, 없는 열 이름은 테이블 위치에 PGV-002으로 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMarkPrimaryKey(t *testing.T) {
	tpos := diagnostic.Pos{File: "m.sql", Line: 1, Col: 1}
	tbl := &schema.Table{Name: "memberships", Pos: tpos, PrimaryKey: []string{"org_id", "ghost", "user_id"},
		Columns: []schema.Column{{Name: "org_id"}, {Name: "user_id"}, {Name: "note"}}}
	got := markPrimaryKey(tbl)
	if !tbl.Columns[0].NotNull || !tbl.Columns[1].NotNull || tbl.Columns[2].NotNull {
		t.Errorf("NotNull = %v %v %v", tbl.Columns[0].NotNull, tbl.Columns[1].NotNull, tbl.Columns[2].NotNull)
	}
	want := diagnostic.Diagnostic{Pos: tpos, Code: schema.CodeUnknownColumn, Message: "PRIMARY KEY column ghost is not a column of table memberships"}
	if len(got) != 1 || !diagnostic.Equal(got[0], filledDiag(want)) {
		t.Errorf("diags = %+v", got)
	}
	noPK := &schema.Table{Name: "logs", Columns: []schema.Column{{Name: "msg"}}}
	if got := markPrimaryKey(noPK); got != nil || noPK.Columns[0].NotNull {
		t.Errorf("no primary key: diags=%v notnull=%v", got, noPK.Columns[0].NotNull)
	}
}
