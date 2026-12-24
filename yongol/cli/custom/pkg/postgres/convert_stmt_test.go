//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertStmt — 문장 종류별로 알맞은 조각을 만들고 지원하지 않는 문장은 PGP-003로 진단한다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertStmt(t *testing.T) {
	cases := []struct {
		sql    string
		start  int    // byte offset of the statement's first token
		create bool   // fragment.create
		table  string // delta.Name; "" = no delta
		what   string // elems[0].what
		diag   string // expected single diagnostic code; "" = none
	}{
		{sql: "CREATE TABLE users (id int);", create: true, table: "users", what: "table users"},
		{sql: "ALTER TABLE users ADD COLUMN email text;", table: "users", what: "ALTER TABLE statement"},
		{sql: "CREATE INDEX users_email ON users (email);", table: "users", what: "CREATE INDEX statement"},
		{sql: "INSERT INTO users VALUES (1);", table: "users", what: "INSERT statement"},
		{sql: "  DROP TABLE users;", start: 2, what: "DropStmt statement", diag: schema.CodeUnsupportedStatement},
		{sql: "CREATE TYPE mood AS ENUM ('a');", what: "CreateEnumStmt statement", diag: schema.CodeUnsupportedStatement},
	}
	for _, c := range cases {
		f, raw := testStmt(t, c.sql)
		fr := convertStmt(f, raw)
		name := ""
		if fr.delta != nil {
			name = fr.delta.Name
		}
		if fr.create != c.create || name != c.table || len(fr.elems) == 0 {
			t.Errorf("%q: create=%v table=%q elems=%d", c.sql, fr.create, name, len(fr.elems))
			continue
		}
		el := fr.elems[0]
		if el.what != c.what || el.start != c.start || el.end != len(c.sql)-1 {
			t.Errorf("%q: elem = %q [%d,%d)", c.sql, el.what, el.start, el.end)
		}
		code := ""
		if len(f.diags) == 1 {
			code = f.diags[0].Code
		}
		if code != c.diag || len(f.diags) > 1 {
			t.Errorf("%q: diags = %v", c.sql, f.diags)
		}
	}

	// The unsupported-statement diagnostic sits at the statement's first token and names its kind.
	f, raw := testStmt(t, "-- note\n  DROP TABLE users;")
	convertStmt(f, raw)
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}, Code: schema.CodeUnsupportedStatement,
		Message: "unsupported statement DropStmt: the DDL may only hold CREATE TABLE, ALTER TABLE ... ADD, CREATE INDEX and INSERT"}
	if len(f.diags) != 1 || !diagnostic.Equal(f.diags[0], filledDiag(want)) {
		t.Errorf("diags = %v", f.diags)
	}
}
