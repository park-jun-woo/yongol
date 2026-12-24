//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what resultSubKind — :one 결과에서 키 sub에 맞는 결과 열이 하나면 그 꼴, 없거나 둘 이상이면 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestResultSubKind(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, score real NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Cols :one
SELECT u.id, u.email, u.score, p.title FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Stars :one
SELECT * FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Cte :one
WITH recent AS (SELECT id FROM posts) SELECT email FROM users WHERE id IN (SELECT id FROM recent);
`)
	if len(qs) != 3 {
		t.Fatalf("queries: %d", len(qs))
	}
	cases := []struct {
		q    int
		sub  string
		want valueKind
	}{
		{0, "id", valueInteger},
		{0, "email", valueString},
		{0, "score", valueNumber},
		{0, "title", valueString},
		{0, "nope", valueUnknown},
		{1, "email", valueString},
		{1, "user-id", valueInteger},
		{1, "id", valueUnknown}, // users.id and posts.id
		{1, "nope", valueUnknown},
		{2, "email", valueUnknown}, // WITH: the unqualified column is not resolved
	}
	for _, c := range cases {
		if got := resultSubKind(&qs[c.q], tables, c.sub); got != c.want {
			t.Errorf("%s: resultSubKind(%q) = %q, want %q", qs[c.q].Name, c.sub, got, c.want)
		}
	}
}
