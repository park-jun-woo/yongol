//ff:func feature=postgres type=test control=sequence
//ff:what convertTableElt — 열 정의는 열로, 테이블 제약은 제약으로 넣고, LIKE 같은 그 밖 요소는 문장 시작 위치에 진단하고 버린다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertTableElt(t *testing.T) {
	sql := "CREATE TABLE t (a int, PRIMARY KEY (a), LIKE src)"
	f, raw := testStmt(t, sql)
	elts := raw.Stmt.GetCreateStmt().TableElts
	tbl := &schema.Table{Name: "t"}

	col, ok := convertTableElt(f, tbl, elts[0], 7)
	if !ok || col != (element{start: 16, end: 21, kind: elemColumn, table: tbl, index: 0, what: "column a"}) {
		t.Errorf("column: %+v, %v", col, ok)
	}
	con, ok := convertTableElt(f, tbl, elts[1], 7)
	if !ok || con != (element{start: 23, end: 38, kind: elemOther, what: "table constraint"}) {
		t.Errorf("constraint: %+v, %v", con, ok)
	}
	like, ok := convertTableElt(f, tbl, elts[2], 7)
	if ok || like != (element{}) {
		t.Errorf("LIKE: %+v, %v, want zero element and false", like, ok)
	}

	if len(tbl.Columns) != 1 || tbl.Columns[0].Name != "a" || !slices.Equal(tbl.PrimaryKey, []string{"a"}) {
		t.Errorf("table = %+v", tbl)
	}
	want := []diagnostic.Diagnostic{{
		Pos:     diagnostic.Pos{File: "t.sql", Line: 1, Col: 8},
		Code:    schema.CodeUnsupportedClause,
		Message: "TableLikeClause in CREATE TABLE t is not supported",
	}}
	if !equalDiags(f.diags, filledDiags(want)) {
		t.Errorf("diags = %+v, want %+v", f.diags, want)
	}
}
