//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what leftmostSelect — 집합 연산의 맨 왼쪽 SELECT(집합 연산이 아니면 그 자신)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// leftmostSelect follows the left branch of set operations down to a
// plain SELECT.
func leftmostSelect(s *pg.SelectStmt) *pg.SelectStmt {
	for s.Op != pg.SetOperation_SETOP_NONE && s.Larg != nil {
		s = s.Larg
	}
	return s
}
