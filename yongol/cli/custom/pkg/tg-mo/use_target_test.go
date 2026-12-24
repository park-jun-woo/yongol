//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what useTarget — 고정 꼴은 그대로, INSERT·UPDATE 대상 열이나 비교 상대 열 참조의 columnTarget, 열을 못 찾으면 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUseTarget(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, active boolean NOT NULL);
CREATE TABLE audit.logs (id bigint NOT NULL, note text NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Find :many
SELECT u.id FROM users u WHERE u.email = @email;
`)
	q := &qs[0]
	cases := []struct {
		use    paramUse
		opaque bool
		want   targetKind
	}{
		{paramUse{Fixed: true, Kind: targetJSON}, false, targetJSON},
		{paramUse{Fixed: true, Kind: targetUnknown, Table: "users", Column: "id"}, false, targetUnknown},
		{paramUse{Table: "users", Column: "active"}, false, targetBool},
		{paramUse{Table: "USERS", Column: "Email"}, false, targetString},
		{paramUse{Schema: "audit", Table: "logs", Column: "note"}, false, targetString},
		{paramUse{Table: "logs", Column: "note"}, false, targetUnknown},
		{paramUse{Table: "users", Column: "nope"}, false, targetUnknown},
		{paramUse{Table: "ghosts", Column: "id"}, false, targetUnknown},
		{paramUse{Qual: "u", Column: "email"}, false, targetString},
		{paramUse{Qual: "u", Column: "email"}, true, targetString},
		{paramUse{Column: "active"}, false, targetBool},
		{paramUse{Column: "active"}, true, targetUnknown},
		{paramUse{Qual: "x", Column: "id"}, false, targetUnknown},
	}
	for _, c := range cases {
		if got := useTarget(c.use, q, tables, c.opaque); got != c.want {
			t.Errorf("useTarget(%+v, %v) = %q, want %q", c.use, c.opaque, got, c.want)
		}
	}
}
