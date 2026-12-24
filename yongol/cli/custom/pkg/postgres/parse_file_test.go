//ff:func feature=postgres type=test control=sequence
//ff:what ParseFile — 파일 하나를 테이블로 바꾸고 위치에 path를 쓰며, 병합 진단까지 위치 순으로 정렬해 낸다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseFile(t *testing.T) {
	sql := "ALTER TABLE ghosts ADD COLUMN x int;\n" +
		"CREATE TABLE users (id bigint PRIMARY KEY);\n" +
		"DROP TABLE old;\n" +
		"CREATE TABLE app.orders (id bigint PRIMARY KEY, user_id bigint NOT NULL REFERENCES users (id));\n"
	tables, diags := ParseFile("db/schema.sql", []byte(sql))
	// Sorted by (Schema, Name): app.orders before public.users.
	if len(tables) != 2 || tables[0].Schema != "app" || tables[0].Name != "orders" || tables[1].Name != "users" {
		t.Fatalf("tables = %+v", tables)
	}
	if tables[1].Pos != (diagnostic.Pos{File: "db/schema.sql", Line: 2, Col: 1}) || !tables[1].Columns[0].NotNull {
		t.Errorf("users = %+v", tables[1])
	}
	if fk := tables[0].ForeignKeys; len(fk) != 1 || fk[0].RefSchema != "public" || fk[0].RefTable != "users" {
		t.Errorf("orders fks = %+v", fk)
	}
	// The unknown-table diagnostic (line 1) is produced after the statement
	// diagnostic (line 3) but must come first.
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "db/schema.sql", Line: 1, Col: 1}, Code: schema.CodeUnknownTable, Message: "table public.ghosts is not created by any CREATE TABLE"},
		{Pos: diagnostic.Pos{File: "db/schema.sql", Line: 3, Col: 1}, Code: schema.CodeUnsupportedStatement, Message: "unsupported statement DropStmt: the DDL may only hold CREATE TABLE, ALTER TABLE ... ADD, CREATE INDEX and INSERT"},
	}
	if len(diags) != 2 || !diagnostic.Equal(diags[0], filledDiag(want[0])) || !diagnostic.Equal(diags[1], filledDiag(want[1])) {
		t.Errorf("diags = %v", diags)
	}

	// A syntax error makes the whole file one diagnostic and no tables.
	tables, diags = ParseFile("bad.sql", []byte("CREATE TABLE users (id int);\nCREATE TABLE ("))
	if len(tables) != 0 || len(diags) != 1 || diags[0].Code != schema.CodeSyntax || diags[0].Pos != (diagnostic.Pos{File: "bad.sql", Line: 2, Col: 14}) {
		t.Errorf("syntax error: tables=%v diags=%v", tables, diags)
	}

	// Empty input: no tables, no diagnostics.
	tables, diags = ParseFile("empty.sql", nil)
	if len(tables) != 0 || len(diags) != 0 {
		t.Errorf("empty: tables=%v diags=%v", tables, diags)
	}
}
