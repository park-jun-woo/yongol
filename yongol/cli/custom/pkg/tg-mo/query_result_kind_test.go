//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what queryResultKind — :many는 목록, :execrows는 정수, :one 열 하나는 그 열 꼴, 그 밖 :one은 행(하위 키는 resultSubKind), 나머지는 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestQueryResultKind(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, age integer NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: List :many
SELECT id, email FROM users;

-- name: Count :execrows
DELETE FROM users WHERE id = @id;

-- name: Exec :exec
DELETE FROM users WHERE id = @id;

-- name: Email :one
SELECT email FROM users WHERE id = @id;

-- name: Age :one
SELECT u.age AS years FROM users u WHERE u.id = @id;

-- name: Total :one
SELECT count(*) FROM users;

-- name: Row :one
SELECT id, email FROM users WHERE id = @id;

-- name: Star :one
SELECT * FROM users WHERE id = @id;

-- name: Sub :one
SELECT email FROM (SELECT email FROM users) s;
`)
	if len(qs) != 9 {
		t.Fatalf("queries: %d", len(qs))
	}
	cases := []struct {
		q    int
		sub  string
		want valueKind
	}{
		{0, "", valueArray},
		{0, "id", valueUnknown},
		{1, "", valueInteger},
		{1, "x", valueUnknown},
		{2, "", valueUnknown},
		{3, "", valueString},
		{3, "email", valueUnknown}, // a single column is the value itself
		{4, "", valueInteger},
		{5, "", valueUnknown},
		{6, "", valueObject},
		{6, "email", valueString},
		{6, "id", valueInteger},
		{6, "nope", valueUnknown},
		{7, "", valueObject},
		{7, "age", valueInteger},
		{8, "", valueUnknown}, // subquery in FROM: opaque
	}
	for _, c := range cases {
		if got := queryResultKind(&qs[c.q], tables, c.sub); got != c.want {
			t.Errorf("%s: queryResultKind(%q) = %q, want %q", qs[c.q].Name, c.sub, got, c.want)
		}
	}
}
