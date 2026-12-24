//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.endsResult — 결과 목록 뒤 절 키워드는 true, IS DISTINCT FROM의 FROM과 다른 토큰은 false
package postgres

import "testing"

func TestSourceFileEndsResult(t *testing.T) {
	cases := []struct {
		sql  string
		i    int
		want bool
	}{
		{"FROM t", 0, true},
		{"a FROM t", 1, true},
		{"a IS DISTINCT FROM b", 3, false},
		{"DISTINCT /* c */ FROM", 2, false},
		{"a INTO", 1, true},
		{"a WHERE", 1, true},
		{"a GROUP", 1, true},
		{"a HAVING", 1, true},
		{"a WINDOW", 1, true},
		{"a ORDER", 1, true},
		{"a LIMIT", 1, true},
		{"a OFFSET", 1, true},
		{"a FETCH", 1, true},
		{"a FOR", 1, true},
		{"a UNION", 1, true},
		{"a INTERSECT", 1, true},
		{"a EXCEPT", 1, true},
		{"a ON", 1, true},
		{"a RETURNING", 1, true},
		{"a AS b", 1, false},
		{"a", 0, false},
	}
	for _, tc := range cases {
		if got := testFile(t, tc.sql).endsResult(tc.i); got != tc.want {
			t.Errorf("endsResult(%q, %d) = %v, want %v", tc.sql, tc.i, got, tc.want)
		}
	}
}
