//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what cteBodyStart — AS [NOT MATERIALIZED] ( 다음 첫 비주석 토큰의 오프셋, "("가 없거나 그 뒤 토큰이 없으면 이름 오프셋
package postgres

import "testing"

func TestCTEBodyStart(t *testing.T) {
	cases := []struct {
		name   string
		sql    string
		offset int
		want   int
	}{
		{"plain", "w AS (SELECT 1)", 0, 6},
		{"columns, NOT MATERIALIZED, comment", "w (c) AS NOT MATERIALIZED ( /* x */ SELECT 1)", 0, 36},
		{"second member", "a AS (SELECT 1), b AS (DELETE FROM t)", 17, 23},
		{"no parenthesis", "w AS", 0, 0},
		{"nothing after parenthesis", "x, w AS ( -- c", 3, 3},
	}
	for _, tc := range cases {
		if got := cteBodyStart(testFile(t, tc.sql), tc.offset); got != tc.want {
			t.Errorf("%s: cteBodyStart = %d, want %d", tc.name, got, tc.want)
		}
	}
}
