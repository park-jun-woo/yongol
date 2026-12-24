//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what numberedSQL — 이름 있는 매개변수를 이름마다 처음 순 $k로 바꾸고(첫 줄 들여쓰기 포함), $N·위치·원문이 안 맞으면 거짓
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestNumberedSQL(t *testing.T) {
	for _, c := range []struct {
		src, sql string
		names    []string
	}{
		{"-- name: Q :many\nSELECT a FROM t\nWHERE id = @id AND b IN (sqlc.slice(bs)) AND c = sqlc.narg(c) AND d = sqlc.arg(id);\n", "SELECT a FROM t\nWHERE id = $1 AND b IN ($2) AND c = $3 AND d = $1", []string{"id", "bs", "c"}},
		{"-- name: Q :one\n  SELECT @x, @y, @x;\n", "SELECT $1, $2, $1", []string{"x", "y"}},
		{"-- name: Q :one\nSELECT 1;\n", "SELECT 1", nil},
	} {
		q := parseQueries(t, "dbs/main/models/x/q.sql", c.src)[0]
		sql, names, ok := numberedSQL(&q)
		if !ok || sql != c.sql || !slices.Equal(names, c.names) {
			t.Errorf("%q: %q %v %v", c.src, sql, names, ok)
		}
	}
	src := "-- name: Q :one\nSELECT a FROM t WHERE id = @id AND b = @b;\n"
	for i, breakIt := range []func(q *schema.Query){
		func(q *schema.Query) { q.Params[0].Text = "@idx" },
		func(q *schema.Query) { q.Params[1].Pos.Line = q.Stmt.Pos.Line - 1 },
		func(q *schema.Query) { q.Params[1].Pos.Line = q.Stmt.Pos.Line + 5 },
		func(q *schema.Query) { q.Params[0], q.Params[1] = q.Params[1], q.Params[0] },
		func(q *schema.Query) { q.Params[1].Pos.Col = 1000 },
	} {
		q := parseQueries(t, "dbs/main/models/x/q.sql", src)[0]
		breakIt(&q)
		if sql, names, ok := numberedSQL(&q); ok || sql != "" || names != nil {
			t.Errorf("broken %d: %q %v %v", i, sql, names, ok)
		}
	}
	q := parseQueries(t, "dbs/main/models/x/q.sql", "-- name: Q :one\nSELECT a FROM t WHERE id = $1;\n")[0]
	if _, _, ok := numberedSQL(&q); ok {
		t.Error("positional: ok")
	}
}
