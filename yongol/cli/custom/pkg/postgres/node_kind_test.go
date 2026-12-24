//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what nodeKind — 문장 노드의 pg_query 종류 이름(*pg_query.Node_ 접두사 제거), 빈 노드는 <nil>
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestNodeKind(t *testing.T) {
	cases := []struct {
		sql  string
		want string
	}{
		{"CREATE EXTENSION pgcrypto", "CreateExtensionStmt"},
		{"CREATE TABLE t (a int)", "CreateStmt"},
		{"ALTER TABLE t ADD COLUMN b int", "AlterTableStmt"},
		{"SELECT 1", "SelectStmt"},
	}
	for _, tc := range cases {
		_, raw := testStmt(t, tc.sql)
		if got := nodeKind(raw.Stmt); got != tc.want {
			t.Errorf("nodeKind(%q) = %q, want %q", tc.sql, got, tc.want)
		}
	}
	if got := nodeKind(&pg.Node{}); got != "<nil>" {
		t.Errorf("nodeKind(empty) = %q, want <nil>", got)
	}
}
