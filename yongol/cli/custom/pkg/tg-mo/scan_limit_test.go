//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.scanLimit — LIMIT·OFFSET 매개변수는 정수로 고정해 묶고, 상수·식·없음은 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanLimit(t *testing.T) {
	for sql, want := range map[string][]paramUse{
		"SELECT a FROM t LIMIT $1 OFFSET $2": {{Number: 1, Fixed: true, Kind: targetInteger}, {Number: 2, Fixed: true, Kind: targetInteger}},
		"SELECT a FROM t OFFSET $3":          {{Number: 3, Fixed: true, Kind: targetInteger}},
		"SELECT a FROM t LIMIT 10":           nil,
		"SELECT a FROM t LIMIT $1 + 1":       nil,
		"SELECT a FROM t":                    nil,
	} {
		tree, err := pg.Parse(sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		s := &sqlScan{}
		s.scanLimit(tree.GetStmts()[0].GetStmt().GetSelectStmt())
		if !slices.Equal(s.Uses, want) {
			t.Errorf("%s: %+v", sql, s.Uses)
		}
	}
}
