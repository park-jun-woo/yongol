//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what endsSpan — 깊이 0의 , ) ; 만 요소 끝, 깊이가 0이 아니거나 다른 토큰이면 아님
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestEndsSpan(t *testing.T) {
	cases := []struct {
		token pg.Token
		depth int
		want  bool
	}{
		{pg.Token_ASCII_44, 0, true},  // ,
		{pg.Token_ASCII_41, 0, true},  // )
		{pg.Token_ASCII_59, 0, true},  // ;
		{pg.Token_ASCII_40, 0, false}, // (
		{pg.Token_IDENT, 0, false},
		{pg.Token_ASCII_44, 1, false},
		{pg.Token_ASCII_41, 1, false},
		{pg.Token_ASCII_59, -1, false},
	}
	for _, tc := range cases {
		if got := endsSpan(&pg.ScanToken{Token: tc.token}, tc.depth); got != tc.want {
			t.Errorf("endsSpan(%v, %d) = %v, want %v", tc.token, tc.depth, got, tc.want)
		}
	}
}
