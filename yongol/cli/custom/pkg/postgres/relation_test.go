//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what relation — 생략한 schema는 public, schema 한정은 그대로, DB(catalog) 한정은 이름은 돌려주되 진단
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRelation(t *testing.T) {
	dbQualified := diagnostic.Diagnostic{
		Pos:     diagnostic.Pos{File: "t.sql", Line: 1, Col: 14},
		Code:    schema.CodeUnsupportedClause,
		Message: "database-qualified name db.app.users is not supported",
	}
	cases := []struct {
		sql          string
		schema, name string
		diags        []diagnostic.Diagnostic
	}{
		{"CREATE TABLE users (id int);", "public", "users", nil},
		{"CREATE TABLE app.Users (id int);", "app", "users", nil},
		{"CREATE TABLE \"App\".\"Users\" (id int);", "App", "Users", nil},
		{"CREATE TABLE db.app.users (id int);", "app", "users", []diagnostic.Diagnostic{dbQualified}},
	}
	for _, c := range cases {
		f, raw := testStmt(t, c.sql)
		gotSchema, gotName := relation(f, raw.Stmt.GetCreateStmt().GetRelation())
		if gotSchema != c.schema || gotName != c.name {
			t.Errorf("%s: relation = (%q, %q), want (%q, %q)", c.sql, gotSchema, gotName, c.schema, c.name)
		}
		if !equalDiags(f.diags, filledDiags(c.diags)) {
			t.Errorf("%s: diags = %+v, want %+v", c.sql, f.diags, c.diags)
		}
	}
}
