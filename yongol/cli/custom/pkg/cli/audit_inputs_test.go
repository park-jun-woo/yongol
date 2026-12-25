//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditInputs — request·query 필드를 바로 넘겨 그대로 저장하는 열만 찾고, WHERE·상수·간접·함수·형이 다른 변환·자리를 모르는 것은 뺀다
package cli

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestAuditInputs(t *testing.T) {
	const ddl = "CREATE TABLE app.keys (id bigint PRIMARY KEY,\nhash text NOT NULL, -- @sensitive\nname varchar(20) NOT NULL, topics text[] NOT NULL, doc jsonb NOT NULL, at date NOT NULL);\n" +
		"CREATE TABLE notes (id bigint PRIMARY KEY, name text NOT NULL, body text NOT NULL);\n"
	const all = "  1. {hash: 맥락[\"issued\"][\"hash\"], name: 맥락[\"request\"][\"title\"], topics: 맥락[\"query\"][\"topics\"], id: 3} 로 `모델`.`Q` 한다\n"
	const both = "  1. {name: 맥락[\"request\"][\"a\"], body: 맥락[\"request\"][\"b\"]} 로 `모델`.`Q` 한다\n"
	const one = "  1. {anything: 맥락[\"request\"][\"a\"]} 로 `모델`.`Q` 한다\n"
	for _, c := range []struct {
		name, sql, do string
		want          []string
	}{
		{"insert select with casts, a where and an issued value", "INSERT INTO app.keys (hash, name, topics, id)\nSELECT @hash::TEXT, @name::TEXT, @topics::TEXT[], @id\nWHERE (SELECT count(*) FROM app.keys) < 1000", all, []string{"app.keys.name", "app.keys.topics"}},
		{"insert values of several rows", "INSERT INTO notes (id, name, body) VALUES (1, @name, 'x'), (2, 'y', sqlc.arg(body))", both, []string{"public.notes.body", "public.notes.name"}},
		{"the column takes the name of the target, not of the parameter", "INSERT INTO notes (id, name, body) VALUES (1, @body, lower(@name))", both, []string{"public.notes.name"}},
		{"update set and where", "UPDATE notes SET body = @body WHERE name = @name", both, []string{"public.notes.body"}},
		{"on conflict set", "INSERT INTO notes (id, name, body) VALUES (1, 'n', 'b') ON CONFLICT (id) DO UPDATE SET name = @name, body = EXCLUDED.body || @body", both, []string{"public.notes.name"}},
		{"with member", "WITH w AS (INSERT INTO notes (id, name, body) VALUES (1, @name, 'b') RETURNING id) UPDATE app.keys SET hash = @body WHERE id = (SELECT id FROM w)", both, []string{"app.keys.hash", "public.notes.name"}},
		{"one parameter takes the one argument", "UPDATE notes SET body = @body WHERE id = 1", one, []string{"public.notes.body"}},
		{"no column list", "INSERT INTO notes VALUES (1, @name, @body)", both, nil},
		{"star before the parameter", "INSERT INTO notes (id, name, body) SELECT n.*, @name, @body FROM notes n", both, nil},
		{"union", "INSERT INTO notes (id, name, body) SELECT 1, @name::text, 'b' UNION SELECT 2, @body::text, 'b'", both, nil},
		{"through a subquery", "INSERT INTO notes (id, name, body) SELECT 1, s.a, s.b FROM (SELECT @name::text AS a, @body::text AS b) s", both, nil},
		{"casts that change the value", "UPDATE app.keys SET name = @name::varchar(3), hash = @body::date WHERE id = 1", both, nil},
		{"cast to the type of the column", "UPDATE app.keys SET at = @name::date, doc = @body::jsonb WHERE id = 1", both, []string{"app.keys.at", "app.keys.doc"}},
		{"unknown table and column", "WITH w AS (UPDATE nowhere SET name = @name WHERE id = 1 RETURNING id) UPDATE notes SET nothing = @body WHERE id = 1", both, nil},
		{"only read", "DELETE FROM notes WHERE name = @name AND body = @body", both, nil},
		{"whole root and nested value", "UPDATE notes SET name = @name, body = @body WHERE id = 1", "  1. {name: 맥락[\"request\"], body: {x: 맥락[\"request\"][\"b\"]}} 로 `모델`.`Q` 한다\n", nil},
		{"two arguments for one parameter", "UPDATE notes SET name = @user_name, body = @body WHERE id = 1", "  1. {user-name: 맥락[\"request\"][\"a\"], username: 맥락[\"request\"][\"b\"], body: \"x\"} 로 `모델`.`Q` 한다\n", nil},
		{"another package", "UPDATE notes SET name = @name, body = @body WHERE id = 1", "  1. {name: 맥락[\"request\"][\"a\"], body: 맥락[\"request\"][\"b\"]} 로 `남`.`Q` 한다\n", nil},
	} {
		fs := auditFixture(t, ddl, "-- name: Q :exec\n"+c.sql+";\n", c.do)
		var got []string
		for _, in := range auditInputs(fs) {
			if in.Database != "main" {
				t.Errorf("%s: database %q", c.name, in.Database)
			}
			got = append(got, in.Schema+"."+in.Table+"."+in.Column)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	fs := auditFixture(t, ddl, "-- name: Q :exec\nUPDATE notes SET body = @body WHERE id = 1;\n", one)
	fs.Databases["other"] = &yongol.Database{Name: "other", Queries: []schema.Query{{Name: "Q"}}}
	fs.Databases["none"], fs.Apps["none"] = nil, nil
	if got := auditInputs(fs); got != nil {
		t.Errorf("query name of two databases: %v", got)
	}
	if got := auditInputs(&yongol.Fullstack{}); got != nil {
		t.Errorf("empty project: %v", got)
	}
}
