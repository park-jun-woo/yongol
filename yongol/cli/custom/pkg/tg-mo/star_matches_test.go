//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what starMatches — * · t.*가 펼치는 열 가운데 kebab 이름이 sub인 열의 값 꼴들, 펼칠 테이블을 모르면 모름 하나
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestStarMatches(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, created_at timestamptz NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Join :one
SELECT *, p.*, g.* FROM users u JOIN posts p ON p.user_id = u.id;

-- name: Cte :one
WITH recent AS (SELECT id FROM posts) SELECT * FROM recent;

-- name: Ghost :one
SELECT * FROM ghosts;
`)
	if len(qs) != 3 {
		t.Fatalf("queries: %d", len(qs))
	}
	unknown := []valueKind{valueUnknown}
	cases := []struct {
		q, col int
		sub    string
		opaque bool
		want   []valueKind
	}{
		{0, 0, "id", false, []valueKind{valueInteger, valueInteger}},
		{0, 0, "created-at", false, []valueKind{valueString}},
		{0, 0, "title", false, []valueKind{valueString}},
		{0, 0, "nope", false, nil},
		{0, 0, "id", true, unknown},
		{0, 1, "id", false, []valueKind{valueInteger}},
		{0, 1, "email", false, nil},
		{0, 1, "title", true, []valueKind{valueString}}, // a qualified star ignores opaque
		{0, 2, "id", false, unknown},
		{1, 0, "id", false, unknown},
		{2, 0, "id", false, unknown},
	}
	for _, c := range cases {
		q := &qs[c.q]
		got := starMatches(q, tables, q.Stmt.Columns[c.col], c.sub, c.opaque)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s col %d: starMatches(%q, %v) = %v, want %v", q.Name, c.col, c.sub, c.opaque, got, c.want)
		}
	}
}
