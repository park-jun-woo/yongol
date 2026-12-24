//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what starTables — 한정어 없는 *가 펼치는 테이블(INSERT·UPDATE·DELETE 대상 먼저, FROM·JOIN 다음), WITH 멤버·DDL에 없는 이름·테이블 없음은 거짓
package tgmo

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestStarTables(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Join :many
SELECT * FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Update :many
UPDATE posts SET title = @title FROM users WHERE users.id = posts.user_id RETURNING *;

-- name: Insert :one
INSERT INTO posts (user_id, title) VALUES (@user_id, @title) RETURNING *;

-- name: Ghost :many
SELECT * FROM users JOIN ghosts ON ghosts.id = users.id;

-- name: Cte :many
WITH recent AS (SELECT id FROM posts) SELECT * FROM recent;

-- name: None :one
SELECT 1;
`)
	cases := []struct {
		want string
		ok   bool
	}{
		{"users,posts", true},
		{"posts,users", true},
		{"posts", true},
		{"", false},
		{"", false},
		{"", false},
	}
	if len(qs) != len(cases) {
		t.Fatalf("queries: %d", len(qs))
	}
	for i, c := range cases {
		ts, ok := starTables(&qs[i], tables)
		var names []string
		for _, tb := range ts {
			names = append(names, tb.Name)
		}
		if got := strings.Join(names, ","); ok != c.ok || (ok && got != c.want) {
			t.Errorf("%s: starTables = %q %v, want %q %v", qs[i].Name, got, ok, c.want, c.ok)
		}
	}
}
