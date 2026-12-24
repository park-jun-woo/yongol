//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.lastTokenEnd — limit 앞 마지막 토큰 끝(주석·; 건너뜀), 없으면 0
package postgres

import "testing"

func TestSourceFileLastTokenEnd(t *testing.T) {
	cases := []struct {
		name  string
		sql   string
		limit int
		want  int
	}{
		// SELECT [0,6) 1 [7,8) ; [8,9) -- c [10,14)
		{"skips trailing ; and comment", "SELECT 1; -- c", 14, 8},
		{"token ending exactly at limit", "SELECT 1; -- c", 8, 8},
		{"token crossing limit excluded", "SELECT 1; -- c", 7, 6},
		{"nothing before limit", "SELECT 1", 3, 0},
		{"only comments and ;", "/* a */ ; -- b", 100, 0},
		{"no tokens", "", 0, 0},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := f.lastTokenEnd(tc.limit); got != tc.want {
			t.Errorf("%s: lastTokenEnd(%d) = %d, want %d", tc.name, tc.limit, got, tc.want)
		}
	}
}
