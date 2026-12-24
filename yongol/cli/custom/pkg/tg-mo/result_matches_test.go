//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what resultMatches — 결과 열이 kebab 키 sub에 쓰는 값 꼴들(이름 다르면 없음, 별칭 우선, *는 starMatches, embed·이름 없는 식은 모름)
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestResultMatches(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, created_at timestamptz NOT NULL);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL, title text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Row :one
SELECT u.id, u.email AS mail, u.created_at, count(*), u.*, sqlc.embed(p), now() AS now_at
FROM users u JOIN posts p ON p.user_id = u.id;
`)
	q := &qs[0]
	cols := q.Stmt.Columns
	if len(cols) != 7 {
		t.Fatalf("columns: %+v", cols)
	}
	cases := []struct {
		col  int
		sub  string
		want []valueKind
	}{
		{0, "id", []valueKind{valueInteger}},
		{0, "email", nil},
		{1, "mail", []valueKind{valueString}},
		{1, "email", nil},
		{2, "created-at", []valueKind{valueString}},
		{2, "created_at", nil},
		{3, "anything", []valueKind{valueUnknown}},
		{4, "email", []valueKind{valueString}},
		{4, "title", nil},
		{5, "p", []valueKind{valueUnknown}},
		{5, "title", nil},
		{6, "now-at", []valueKind{valueUnknown}},
		{6, "now", nil},
	}
	for _, c := range cases {
		got := resultMatches(q, tables, cols[c.col], c.sub, false)
		if !slices.Equal(got, c.want) {
			t.Errorf("resultMatches(%s, %q) = %v, want %v", cols[c.col].Expr, c.sub, got, c.want)
		}
	}
}
