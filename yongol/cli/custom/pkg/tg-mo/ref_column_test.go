//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what refColumn — 한정 참조는 qualTable로, 한정어 없는 참조는 불투명·WITH 없고 그 열을 가진 테이블이 하나일 때만
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRefColumn(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Join :many
SELECT u.id, p.title FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Cte :many
WITH recent AS (SELECT id FROM posts) SELECT u.email FROM users u JOIN recent r ON r.id = u.id;
`)
	if len(qs) != 2 {
		t.Fatalf("queries: %d", len(qs))
	}
	cases := []struct {
		q           int
		qual, col   string
		opaque      bool
		table, want string
	}{
		{0, "u", "email", false, "users", "email"},
		{0, "u", "EMAIL", false, "users", "email"},
		{0, "p", "id", false, "posts", "id"},
		{0, "p", "id", true, "posts", "id"}, // a qualified reference ignores opaque
		{0, "u", "title", false, "", ""},
		{0, "x", "id", false, "", ""},
		{0, "", "email", false, "users", "email"},
		{0, "", "Title", false, "posts", "title"},
		{0, "", "id", false, "", ""}, // both tables have id
		{0, "", "nope", false, "", ""},
		{0, "", "email", true, "", ""},
		{1, "u", "email", false, "users", "email"},
		{1, "", "email", false, "", ""}, // WITH: unqualified not resolved
		{1, "r", "id", false, "", ""},
	}
	for _, c := range cases {
		got := refColumn(&qs[c.q], tables, c.qual, c.col, c.opaque)
		var want *schema.Column
		if c.want != "" {
			want = tableNamed(tables, "", c.table).Column(c.want)
		}
		if got != want {
			t.Errorf("%s: refColumn(%q, %q, %v) = %v, want %s.%s", qs[c.q].Name, c.qual, c.col, c.opaque, got, c.table, c.want)
		}
	}
}
