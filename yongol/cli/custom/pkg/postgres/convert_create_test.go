//ff:func feature=postgres type=test control=sequence
//ff:what convertCreate — CREATE TABLE을 새 테이블 조각(create=true)으로: 이름·위치·열·제약, 테이블 요소가 맨 앞, 미지원 절은 문장 시작에 진단
package postgres

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertCreate(t *testing.T) {
	sql := "-- head\n" +
		"CREATE TABLE app.users (\n" +
		"  id int,\n" +
		"  CHECK (id > 0)\n" +
		") TABLESPACE ts;\n"
	f, raw := testStmt(t, sql)
	start, end := strings.Index(sql, "CREATE"), strings.Index(sql, ";")
	fr := convertCreate(f, raw.Stmt.GetCreateStmt(), start, end)

	tbl := fr.delta
	stmtPos := diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}
	if !fr.create || tbl.Schema != "app" || tbl.Name != "users" || tbl.Pos != stmtPos {
		t.Fatalf("fragment create=%v delta=%+v", fr.create, tbl)
	}
	if len(tbl.Columns) != 1 || tbl.Columns[0].RawType != "int4" || len(tbl.Checks) != 1 {
		t.Errorf("delta = %+v", tbl)
	}
	if len(fr.elems) != 3 {
		t.Fatalf("elems = %+v, want table, column, constraint", fr.elems)
	}
	if want := (element{start: start, end: end, kind: elemTable, table: tbl, what: "table users"}); fr.elems[0] != want {
		t.Errorf("table element = %+v, want %+v", fr.elems[0], want)
	}
	if fr.elems[1].what != "column id" || fr.elems[2].what != "table constraint" {
		t.Errorf("elems = %+v", fr.elems[1:])
	}
	want := []diagnostic.Diagnostic{{Pos: stmtPos, Code: schema.CodeUnsupportedClause, Message: "TABLESPACE in CREATE TABLE is not supported"}}
	if !equalDiags(f.diags, filledDiags(want)) {
		t.Errorf("diags = %+v, want %+v", f.diags, want)
	}
}
