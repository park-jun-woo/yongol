//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what reportMissingSemicolon — 마지막 문장 뒤에 ;이 없을 때만(주석 뒤 ;은 있음) 그 끝에 진단하고 문장이 없으면 조용한지
package postgres

import (
	"slices"
	"testing"
)

func TestReportMissingSemicolon(t *testing.T) {
	const msg = `MOP-008 the last statement is not terminated by ";": sqlc rejects it (missing semicolon at end of file)`
	cases := []struct {
		name string
		sql  string
		want []string
	}{
		{"no statement", "-- only a comment\n", []string{}},
		{"terminated", "SELECT 1;\n", []string{}},
		{"semicolon after a comment", "SELECT 1 -- c\n;", []string{}},
		{"last one unterminated", "SELECT 1;\nSELECT 2 -- c\n", []string{"2:9 " + msg}},
	}
	for _, tc := range cases {
		qf, stmts := testQueryFile(t, tc.sql)
		reportMissingSemicolon(qf, stmts)
		if d := diagLines(qf.diags); !slices.Equal(d, tc.want) {
			t.Errorf("%s: diags %q, want %q", tc.name, d, tc.want)
		}
	}
}
