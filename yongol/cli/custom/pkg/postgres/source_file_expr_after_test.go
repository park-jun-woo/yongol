//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.exprAfter — kind 토큰 다음부터 stopOffset·요소 끝 전까지의 식 원문, 토큰이 없으면 빈 문자열
package postgres

import (
	"math"
	"strings"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSourceFileExprAfter(t *testing.T) {
	sql := "a int DEFAULT (1 + 2) * 3 NOT NULL, b int DEFAULT now()"
	f := testFile(t, sql)
	cases := []struct {
		name   string
		offset int
		kind   pg.Token
		stop   int
		want   string
	}{
		{"stop before NOT", 0, pg.Token_DEFAULT, strings.Index(sql, "NOT"), "(1 + 2) * 3"},
		{"to element end", 0, pg.Token_DEFAULT, math.MaxInt, "(1 + 2) * 3 NOT NULL"},
		{"second element to end of input", strings.Index(sql, "b int"), pg.Token_DEFAULT, math.MaxInt, "now()"},
		{"no such token", 0, pg.Token_CHECK, math.MaxInt, ""},
		{"nothing after token", len(sql) - 1, pg.Token_ASCII_41, math.MaxInt, ""},
	}
	for _, tc := range cases {
		if got := f.exprAfter(tc.offset, tc.kind, tc.stop); got != tc.want {
			t.Errorf("%s: exprAfter = %q, want %q", tc.name, got, tc.want)
		}
	}
}
