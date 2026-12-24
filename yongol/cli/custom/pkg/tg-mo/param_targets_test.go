//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what paramTargets — 이름 매개변수마다 아는 받기 꼴(sqlc.slice는 array), 모르는 것은 빠지고 $N이 있거나 못 파싱하면 nil
package tgmo

import (
	"maps"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParamTargets(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, age integer NOT NULL, active boolean NOT NULL, meta jsonb NOT NULL, score real NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Find :many
SELECT * FROM users
WHERE id = @id AND email LIKE @pattern AND age > sqlc.arg(min_age)
LIMIT @lim OFFSET @off;

-- name: Insert :exec
INSERT INTO users (email, active, meta) VALUES (@email, @active, @meta);

-- name: Update :exec
UPDATE users SET score = @score WHERE id = @id::int8;

-- name: Loose :many
SELECT * FROM users WHERE id = @a OR @a IS NULL OR email = @b OR age = @b OR age + @c > 0;

-- name: Slice :many
SELECT * FROM users WHERE id IN (sqlc.slice(ids)) AND email = @email;

-- name: Positional :many
SELECT * FROM users WHERE id = $1;
`)
	if len(qs) != 6 {
		t.Fatalf("queries: %d", len(qs))
	}
	cases := []map[string]targetKind{
		{"id": targetInteger, "pattern": targetString, "min_age": targetInteger, "lim": targetInteger, "off": targetInteger},
		{"email": targetString, "active": targetBool, "meta": targetJSON},
		{"score": targetFloat, "id": targetInteger},
		{},
		{"ids": targetArray, "email": targetString},
		nil,
	}
	for i, want := range cases {
		got := paramTargets(&qs[i], tables)
		if (got == nil) != (want == nil) || !maps.Equal(got, want) {
			t.Errorf("%s: paramTargets = %v, want %v", qs[i].Name, got, want)
		}
	}
	if got := paramTargets(&schema.Query{SQL: "SELEC nothing"}, tables); got != nil {
		t.Errorf("unparsable: %v", got)
	}
}
