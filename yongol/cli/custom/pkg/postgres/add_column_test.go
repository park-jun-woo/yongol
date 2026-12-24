//ff:func feature=postgres type=test control=sequence
//ff:what addColumn — 열을 타입·위치·제약과 함께 넣고, 미지원 열 절은 열 이름 위치에 진단, 요소 구간은 열 끝(주석 제외)까지
package postgres

import (
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAddColumn(t *testing.T) {
	sql := "CREATE TABLE t (\n" +
		"  id bigserial PRIMARY KEY,\n" +
		"  name varchar(50) COLLATE \"C\" NOT NULL -- c\n" +
		");\n"
	f, raw := testStmt(t, sql)
	elts := raw.Stmt.GetCreateStmt().TableElts
	tbl := &schema.Table{Name: "t"}
	e0 := addColumn(f, tbl, elts[0].GetColumnDef())
	e1 := addColumn(f, tbl, elts[1].GetColumnDef())

	idStart, nameStart := strings.Index(sql, "id "), strings.Index(sql, "name ")
	want0 := element{start: idStart, end: strings.Index(sql, "KEY") + 3, kind: elemColumn, table: tbl, index: 0, what: "column id"}
	want1 := element{start: nameStart, end: strings.Index(sql, "NULL") + 4, kind: elemColumn, table: tbl, index: 1, what: "column name"}
	if e0 != want0 || e1 != want1 {
		t.Errorf("elements = %+v, %+v, want %+v, %+v", e0, e1, want0, want1)
	}
	wantCols := []schema.Column{
		{Name: "id", Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}, Type: schema.Type{Kind: schema.KindInteger, Bits: 64}, RawType: "serial8", NotNull: true},
		{Name: "name", Pos: diagnostic.Pos{File: "t.sql", Line: 3, Col: 3}, Type: schema.Type{Kind: schema.KindString, Length: 50}, RawType: "varchar(50)", NotNull: true},
	}
	if !slices.Equal(tbl.Columns, wantCols) {
		t.Errorf("columns = %+v, want %+v", tbl.Columns, wantCols)
	}
	if !slices.Equal(tbl.PrimaryKey, []string{"id"}) {
		t.Errorf("primary key = %v, want [id]", tbl.PrimaryKey)
	}
	wantDiags := []diagnostic.Diagnostic{{Pos: wantCols[1].Pos, Code: schema.CodeUnsupportedClause, Message: "COLLATE in column name is not supported"}}
	if !equalDiags(f.diags, filledDiags(wantDiags)) {
		t.Errorf("diags = %+v, want %+v", f.diags, wantDiags)
	}
}
