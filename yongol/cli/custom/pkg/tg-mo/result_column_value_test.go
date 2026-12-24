//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what resultColumnValue — 평범한 열 참조 결과 열은 그 DDL 열의 columnValue, *·식·못 찾는 열은 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestResultColumnValue(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE users (id bigint PRIMARY KEY, email text NOT NULL, score real NOT NULL, balance numeric NOT NULL);
`))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl: %v", diags)
	}
	qs := parseQueries(t, "dbs/main/models/x/q.sql", `-- name: Row :one
SELECT u.id, email AS mail, u.score, u.balance, count(*) AS n, u.*, u.nope FROM users u;
`)
	cols := qs[0].Stmt.Columns
	want := []valueKind{valueInteger, valueString, valueNumber, valueUnknown, valueUnknown, valueUnknown, valueUnknown}
	if len(cols) != len(want) {
		t.Fatalf("columns: %+v", cols)
	}
	for i, c := range cols {
		if got := resultColumnValue(&qs[0], tables, c, false); got != want[i] {
			t.Errorf("resultColumnValue(%s) = %q, want %q", c.Expr, got, want[i])
		}
	}
	if got := resultColumnValue(&qs[0], tables, cols[1], true); got != valueUnknown {
		t.Errorf("opaque unqualified: %q", got)
	}
	if got := resultColumnValue(&qs[0], tables, cols[0], true); got != valueInteger {
		t.Errorf("opaque qualified: %q", got)
	}
}
