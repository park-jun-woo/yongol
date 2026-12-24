//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.scanCoalesce — COALESCE 인자 중 열 참조가 꼭 하나면 매개변수 인자들을 그 열에 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanCoalesce records the parameters of COALESCE(sqlc.narg(x), col):
// sqlc types them after the one column reference among the arguments.
// With no column, or two, they are left unbound.
func (s *sqlScan) scanCoalesce(x *pg.CoalesceExpr) {
	var col *pg.Node
	for _, a := range x.GetArgs() {
		if _, _, ok := columnRefName(a); ok && col != nil {
			return
		} else if ok {
			col = a
		}
	}
	for _, a := range x.GetArgs() {
		s.bindColumn(col, a)
	}
}
