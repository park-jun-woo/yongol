//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what withClause — SELECT·INSERT·UPDATE·DELETE의 WITH 절, WITH 없는 문장과 그 밖 문장(MERGE 포함)은 nil
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestWithClause(t *testing.T) {
	sql := "WITH w1 AS (SELECT 1) SELECT * FROM w1;\n" +
		"WITH w2 AS (SELECT 1) INSERT INTO t SELECT * FROM w2;\n" +
		"WITH w3 AS (SELECT 1) UPDATE t SET a = 1;\n" +
		"WITH w4 AS (SELECT 1) DELETE FROM t;\n" +
		"SELECT 1;\n" +
		"WITH w5 AS (SELECT 1) MERGE INTO t USING w5 ON true WHEN MATCHED THEN DELETE;\n" +
		"CREATE TABLE x (a int);\n"
	_, stmts := testQueryFile(t, sql)
	want := []string{"w1", "w2", "w3", "w4", "", "", ""}
	for i, w := range want {
		got := withClause(stmts[i].Stmt)
		name := ""
		if got != nil {
			name = got.Ctes[0].GetCommonTableExpr().Ctename
		}
		if name != w || (w == "") != (got == nil) {
			t.Errorf("stmt %d: got %+v, want %q", i, got, w)
		}
	}
	if got := withClause(&pg.Node{}); got != nil {
		t.Errorf("empty node: got %+v, want nil", got)
	}
}
