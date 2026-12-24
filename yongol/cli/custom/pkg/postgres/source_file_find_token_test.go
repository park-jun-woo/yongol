//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.findToken — from 번부터 주어진 종류의 첫 토큰 번호, 없으면 토큰 수
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSourceFileFindToken(t *testing.T) {
	// tokens: 0 a  1 DEFAULT  2 (  3 1  4 )  5 DEFAULT
	f := testFile(t, "a DEFAULT (1) DEFAULT")
	cases := []struct {
		name string
		from int
		kind pg.Token
		want int
	}{
		{"first match", 0, pg.Token_DEFAULT, 1},
		{"match at from", 1, pg.Token_DEFAULT, 1},
		{"later match", 2, pg.Token_DEFAULT, 5},
		{"paren", 0, pg.Token_ASCII_40, 2},
		{"none after from", 3, pg.Token_ASCII_40, 6},
		{"from past end", 6, pg.Token_DEFAULT, 6},
	}
	for _, tc := range cases {
		if got := f.findToken(tc.from, tc.kind); got != tc.want {
			t.Errorf("%s: findToken(%d) = %d, want %d", tc.name, tc.from, got, tc.want)
		}
	}
}
