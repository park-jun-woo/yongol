//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what tableNamed — 스키마 없으면 public, 이름·스키마 대소문자 무시, 없는 테이블·다른 스키마는 nil
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTableNamed(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY);
CREATE TABLE audit.logs (id bigint NOT NULL);
`))
	if !diagnostic.Generable(diags) || len(tables) != 2 {
		t.Fatalf("ddl: %v %d", diags, len(tables))
	}
	cases := []struct {
		schema, name string
		want         string
	}{
		{"", "users", "public.users"},
		{"", "USERS", "public.users"},
		{"public", "users", "public.users"},
		{"PUBLIC", "Users", "public.users"},
		{"audit", "logs", "audit.logs"},
		{"Audit", "LOGS", "audit.logs"},
		{"", "logs", ""},
		{"audit", "users", ""},
		{"", "ghosts", ""},
	}
	for _, c := range cases {
		got := tableNamed(tables, c.schema, c.name)
		name := ""
		if got != nil {
			name = got.Schema + "." + got.Name
		}
		if name != c.want {
			t.Errorf("tableNamed(%q, %q) = %q, want %q", c.schema, c.name, name, c.want)
		}
	}
	for i := range tables {
		if tableNamed(tables, tables[i].Schema, tables[i].Name) != &tables[i] {
			t.Errorf("tableNamed(%s.%s): want a pointer into tables", tables[i].Schema, tables[i].Name)
		}
	}
	if tableNamed(nil, "", "users") != nil {
		t.Error("nil tables")
	}
}
