//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.scanTypeCast — 매개변수를 바로 형 변환하면 그 형의 꼴(배열·모르는 형 포함)로 고정해 묶고, 열·식의 형 변환은 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanTypeCast(t *testing.T) {
	for expr, want := range map[string][]paramUse{
		"$1::int8":            {{Number: 1, Fixed: true, Kind: targetInteger}},
		"$2::text[]":          {{Number: 2, Fixed: true, Kind: targetArray}},
		"$3::boolean":         {{Number: 3, Fixed: true, Kind: targetBool}},
		"CAST($4 AS numeric)": {{Number: 4, Fixed: true, Kind: targetDecimal}},
		"$5::public.mytype":   {{Number: 5, Fixed: true, Kind: targetUnknown}},
		"a::int8":             nil,
		"($1 + 1)::int8":      nil,
	} {
		tree, err := pg.Parse("SELECT " + expr + " FROM t")
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		s := &sqlScan{}
		s.scanTypeCast(tree.GetStmts()[0].GetStmt().GetSelectStmt().GetTargetList()[0].GetResTarget().GetVal().GetTypeCast())
		if !slices.Equal(s.Uses, want) {
			t.Errorf("%s: %+v", expr, s.Uses)
		}
	}
}
