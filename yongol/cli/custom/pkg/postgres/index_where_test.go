//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what indexWhere — 키 목록 뒤 괄호 밖 첫 WHERE부터 문장 끝까지의 술어 원문을 잘라 내고, 없거나 문장 끝 뒤에만 있으면 빈 문자열
package postgres

import (
	"strings"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestIndexWhere(t *testing.T) {
	cases := []struct {
		name, sql, stmt, want string
		fromParen             bool // start after the first ")" (the key list); otherwise before token 0
	}{
		{"partial index", "CREATE INDEX ON t (a) WHERE (a > 0) AND b IS NULL  ;", "CREATE INDEX ON t (a) WHERE (a > 0) AND b IS NULL", "(a > 0) AND b IS NULL", true},
		{"WHERE inside parentheses is skipped", "(SELECT 1 WHERE x) WHERE  y", "(SELECT 1 WHERE x) WHERE  y", "y", false},
		{"no WHERE", "CREATE INDEX ON t (a) WITH (fillfactor = 70);", "CREATE INDEX ON t (a) WITH (fillfactor = 70)", "", true},
		{"WHERE after the statement end", "CREATE INDEX ON t (a); SELECT 1 WHERE x", "CREATE INDEX ON t (a)", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := testFile(t, tc.sql)
			from := map[bool]int{true: f.findToken(0, pg.Token_ASCII_41), false: -1}[tc.fromParen]
			if got := indexWhere(f, from, len(tc.stmt)); got != tc.want || !strings.HasPrefix(tc.sql, tc.stmt) {
				t.Errorf("indexWhere = %q, want %q", got, tc.want)
			}
		})
	}
}
