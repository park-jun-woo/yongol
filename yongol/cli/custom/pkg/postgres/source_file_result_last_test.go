//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.resultLast — 깊이 0의 , ) ;·절 키워드·입력 끝에서 멈추고 마지막 비주석 토큰을 돌려준다(괄호 안 FROM은 계속)
package postgres

import "testing"

func TestSourceFileResultLast(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		from int
		want int
	}{
		// a , b
		{"comma at depth 0", "a, b", 0, 0},
		// f ( a , b ) /* c */ FROM t
		{"call then FROM", "f(a, b) /* c */ FROM t", 0, 5},
		// extract ( year FROM d ) x
		{"FROM inside parentheses, end of input", "extract(year FROM d) x", 0, 6},
		// a IS DISTINCT FROM b WHERE
		{"IS DISTINCT FROM is not a clause", "a IS DISTINCT FROM b WHERE c", 0, 4},
		{"trailing comment", "a -- c", 0, 0},
		{"second item", "a, b + 1 ORDER BY 1", 2, 4},
		{"from past end", "a", 1, 1},
	}
	for _, tc := range cases {
		if got := testFile(t, tc.sql).resultLast(tc.from); got != tc.want {
			t.Errorf("%s: resultLast = %d, want %d", tc.name, got, tc.want)
		}
	}
}
