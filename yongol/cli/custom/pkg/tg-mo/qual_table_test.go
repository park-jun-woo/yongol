//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what qualTable — 별칭·별칭 없는 테이블 이름이 가리키는 DDL 테이블, WITH 멤버·없는 테이블·두 갈래 별칭은 nil
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestQualTable(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
CREATE TABLE audit.logs (id bigint NOT NULL, note text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Join :many
SELECT u.id, p.title FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Bare :many
SELECT users.id FROM users;

-- name: Cte :many
WITH recent AS (SELECT id FROM users) SELECT recent.id FROM recent;

-- name: Reused :many
SELECT t.id FROM users t WHERE EXISTS (SELECT 1 FROM posts t WHERE t.user_id = 1);

-- name: Same :many
SELECT t.id FROM users t WHERE EXISTS (SELECT 1 FROM users t WHERE t.id = 1);

-- name: Ghost :many
SELECT g.id FROM ghosts g;

-- name: Audit :many
SELECT l.note FROM audit.logs l;
`)
	if len(qs) != 7 {
		t.Fatalf("queries: %d", len(qs))
	}
	cases := []struct {
		q    int
		qual string
		want string
	}{
		{0, "u", "users"},
		{0, "U", "users"},
		{0, "p", "posts"},
		{0, "users", ""}, // aliased: the name no longer qualifies
		{0, "x", ""},
		{1, "users", "users"},
		{1, "USERS", "users"},
		{2, "recent", ""},
		{3, "t", ""}, // users and posts under one alias
		{4, "t", "users"},
		{5, "g", ""},
		{6, "l", "logs"},
	}
	for _, c := range cases {
		got := qualTable(&qs[c.q], tables, c.qual)
		name := ""
		if got != nil {
			name = got.Name
		}
		if name != c.want {
			t.Errorf("%s: qualTable(%q) = %q, want %q", qs[c.q].Name, c.qual, name, c.want)
		}
	}
}
