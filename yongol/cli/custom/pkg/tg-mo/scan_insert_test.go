//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.scanInsert — VALUES 줄마다·SELECT 목록의 매개변수를 같은 자리 열에, ON CONFLICT SET도 묶고, 열 목록 없는 INSERT는 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanInsert(t *testing.T) {
	for sql, want := range map[string][]paramUse{
		"INSERT INTO s.t (a, b) VALUES ($1, $2), ($3, 4) ON CONFLICT (a) DO UPDATE SET b = $5": {
			{Number: 1, Schema: "s", Table: "t", Column: "a"}, {Number: 2, Schema: "s", Table: "t", Column: "b"},
			{Number: 3, Schema: "s", Table: "t", Column: "a"}, {Number: 5, Schema: "s", Table: "t", Column: "b"},
		},
		"INSERT INTO t (a, b) SELECT $1, $2": {{Number: 1, Table: "t", Column: "a"}, {Number: 2, Table: "t", Column: "b"}},
		"INSERT INTO t VALUES ($1, $2)":      nil,
		"INSERT INTO t (a, b) VALUES ($1)":   nil,
		"INSERT INTO t DEFAULT VALUES":       nil,
	} {
		tree, err := pg.Parse(sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		s := &sqlScan{}
		s.scanInsert(tree.GetStmts()[0].GetStmt().GetInsertStmt())
		if !slices.Equal(s.Uses, want) {
			t.Errorf("%s: %+v", sql, s.Uses)
		}
	}
}
