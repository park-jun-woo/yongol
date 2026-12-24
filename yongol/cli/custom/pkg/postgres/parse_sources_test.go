//ff:func feature=postgres type=test control=sequence
//ff:what parseSources — 여러 파일의 조각을 모아 파일 경계를 넘어 합치고, 파일별·병합 진단을 모두 모은다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseSources(t *testing.T) {
	srcs := []source{
		// ALTER, INDEX and INSERT come before the CREATE TABLE in another file.
		{path: "1.sql", src: []byte("ALTER TABLE users ADD COLUMN email text NOT NULL;\nCREATE UNIQUE INDEX users_email ON users (email);\n-- @sentinel\nINSERT INTO users VALUES (1) ON CONFLICT DO NOTHING;\n")},
		{path: "2.sql", src: []byte("CREATE TABLE (")},
		{path: "3.sql", src: []byte("CREATE TABLE users (id bigint PRIMARY KEY);\nALTER TABLE ghosts ADD COLUMN x int;\n")},
	}
	tables, diags := parseSources(srcs)
	if len(tables) != 1 {
		t.Fatalf("tables = %+v", tables)
	}
	u := tables[0]
	if u.Name != "users" || len(u.Columns) != 2 || u.Columns[0].Name != "id" || u.Columns[1].Name != "email" {
		t.Errorf("users columns = %+v", u.Columns)
	}
	if u.Pos != (diagnostic.Pos{File: "3.sql", Line: 1, Col: 1}) {
		t.Errorf("users pos = %+v", u.Pos)
	}
	if len(u.Indexes) != 1 || u.Indexes[0].Name != "users_email" || u.Indexes[0].Pos.File != "1.sql" || len(u.Inserts) != 1 {
		t.Errorf("indexes=%+v inserts=%+v", u.Indexes, u.Inserts)
	}
	// Per-file diagnostics first (in source order), then merge diagnostics; not sorted here.
	if len(diags) != 2 {
		t.Fatalf("diags = %v", diags)
	}
	if diags[0].Code != schema.CodeSyntax || diags[0].File != "2.sql" {
		t.Errorf("diags[0] = %v", diags[0])
	}
	unknown := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "3.sql", Line: 2, Col: 1}, Code: schema.CodeUnknownTable, Message: "table public.ghosts is not created by any CREATE TABLE"}
	if !diagnostic.Equal(diags[1], filledDiag(unknown)) {
		t.Errorf("diags[1] = %v", diags[1])
	}

	tables, diags = parseSources(nil)
	if len(tables) != 0 || diags != nil {
		t.Errorf("no sources: tables=%v diags=%v", tables, diags)
	}
}
