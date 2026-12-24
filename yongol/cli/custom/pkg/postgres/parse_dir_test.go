//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what ParseDir — 디렉터리의 *.sql을 파일 간 병합(뒤 파일 CREATE TABLE에 앞 파일 ALTER·INDEX)하고, 진단을 정렬하며, 두 번 돌려도 같은 결과를 낸다
package postgres

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseDir(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"01_alter.sql":       "ALTER TABLE users ADD COLUMN email text NOT NULL;\nCREATE UNIQUE INDEX users_email ON users (email);\nDROP TABLE legacy;\n",
		"02_users.sql":       "-- @archived\nCREATE TABLE users (\n  id bigint PRIMARY KEY\n);\n-- @sentinel\nINSERT INTO users (id) VALUES (0) ON CONFLICT DO NOTHING;\n",
		"03_orders.sql":      "CREATE TABLE orders (id bigint PRIMARY KEY, buyer_id bigint NOT NULL REFERENCES users (id));\nALTER TABLE ghosts ADD COLUMN x int;\n",
		".latest_schema.sql": "CREATE TABLE hidden (id int);\n",
		"notes.txt":          "CREATE TABLE notes (id int);\n",
		"sub/nested.sql":     "CREATE TABLE nested (id int);\n",
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "gone.sql"), filepath.Join(dir, "x.sql")); err != nil {
		t.Fatal(err)
	}

	tables, diags := ParseDir(dir)
	if len(tables) != 2 || tables[0].Name != "orders" || tables[1].Name != "users" {
		t.Fatalf("tables = %+v", tables)
	}
	u := tables[1]
	if u.Pos != (diagnostic.Pos{File: filepath.Join(dir, "02_users.sql"), Line: 2, Col: 1}) || !u.Archived {
		t.Errorf("users pos=%+v archived=%v", u.Pos, u.Archived)
	}
	// 01_alter.sql's ADD COLUMN and CREATE INDEX land on the table 02_users.sql creates.
	if len(u.Columns) != 2 || u.Columns[1].Name != "email" || !u.Columns[1].NotNull || u.Columns[1].Pos.File != filepath.Join(dir, "01_alter.sql") {
		t.Errorf("users columns = %+v", u.Columns)
	}
	if len(u.Indexes) != 1 || u.Indexes[0].Name != "users_email" || !u.Indexes[0].Unique || len(u.Inserts) != 1 {
		t.Errorf("users indexes=%+v inserts=%+v", u.Indexes, u.Inserts)
	}

	// Read, statement and merge diagnostics, sorted by file then line.
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: filepath.Join(dir, "01_alter.sql"), Line: 3, Col: 1}, Code: schema.CodeUnsupportedStatement, Message: "unsupported statement DropStmt: the DDL may only hold CREATE TABLE, ALTER TABLE ... ADD, CREATE INDEX and INSERT"},
		{Pos: diagnostic.Pos{File: filepath.Join(dir, "03_orders.sql"), Line: 2, Col: 1}, Code: schema.CodeUnknownTable, Message: "table public.ghosts is not created by any CREATE TABLE"},
	}
	if len(diags) != 3 || !diagnostic.Equal(diags[0], filledDiag(want[0])) || !diagnostic.Equal(diags[1], filledDiag(want[1])) {
		t.Fatalf("diags = %v", diags)
	}
	if diags[2].Pos != (diagnostic.Pos{File: filepath.Join(dir, "x.sql")}) || diags[2].Code != schema.CodeRead {
		t.Errorf("diags[2] = %v", diags[2])
	}

	// Deterministic: a second run gives exactly the same output.
	tables2, diags2 := ParseDir(dir)
	if fmt.Sprintf("%#v", tables2) != fmt.Sprintf("%#v", tables) || fmt.Sprintf("%#v", diags2) != fmt.Sprintf("%#v", diags) {
		t.Errorf("second run differs:\n%#v\n%#v", tables2, diags2)
	}

	// Missing directory: no tables, one read diagnostic.
	missing := filepath.Join(dir, "missing")
	tables, diags = ParseDir(missing)
	if len(tables) != 0 || len(diags) != 1 || diags[0].Code != schema.CodeRead || diags[0].Pos != (diagnostic.Pos{File: missing}) {
		t.Errorf("missing dir: tables=%v diags=%v", tables, diags)
	}
}
