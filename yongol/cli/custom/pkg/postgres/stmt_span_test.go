//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what stmtSpan — 앞 주석·공백과 끝 ; 를 뺀 문장 구간, StmtLen 0(입력 끝까지)과 토큰이 없는 경우
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestStmtSpan(t *testing.T) {
	two := "-- c\nSELECT 1; SELECT 2 ;\n"
	one := "SELECT 1 -- x\n"
	twoTree, err := pg.Parse(two)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	oneTree, err := pg.Parse(one)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	cases := []struct {
		name       string
		sql        string
		raw        *pg.RawStmt
		start, end int
	}{
		{"leading comment trimmed, ; excluded", two, twoTree.Stmts[0], 5, 13},
		{"second statement", two, twoTree.Stmts[1], 15, 23},
		{"StmtLen 0 runs to end, trailing comment trimmed", one, oneTree.Stmts[0], 0, 8},
		{"no token at or after location", "-- x", &pg.RawStmt{}, 4, 0},
	}
	for _, tc := range cases {
		start, end := stmtSpan(testFile(t, tc.sql), tc.raw)
		if start != tc.start || end != tc.end {
			t.Errorf("%s: stmtSpan = (%d, %d), want (%d, %d)", tc.name, start, end, tc.start, tc.end)
		}
	}
}
