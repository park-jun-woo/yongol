//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what refTables — 쿼리가 어디서든 참조한 DDL 테이블을 원문 순서로 한 번씩, WITH 멤버·DDL에 없는 이름은 뺀다
package tgmo

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRefTables(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY);
CREATE TABLE posts (id bigint PRIMARY KEY, user_id bigint NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Many :many
WITH recent AS (SELECT id FROM posts)
SELECT u.id FROM users u JOIN recent r ON r.id = u.id
JOIN ghosts g ON g.id = u.id
WHERE EXISTS (SELECT 1 FROM users v WHERE v.id = u.id);

-- name: None :many
SELECT 1;
`)
	if len(qs) != 2 {
		t.Fatalf("queries: %d", len(qs))
	}
	var names []string
	for _, tb := range refTables(&qs[0], tables) {
		names = append(names, tb.Name)
	}
	if got := strings.Join(names, ","); got != "posts,users" {
		t.Errorf("refTables = %q, want posts,users", got)
	}
	if got := refTables(&qs[1], tables); len(got) != 0 {
		t.Errorf("no tables: %v", got)
	}
}
