//ff:func feature=tgmo type=util control=sequence
//ff:what sqlScan.scanAExpr — 비교·IN·LIKE·ILIKE의 한쪽이 열 참조, 다른 쪽이 매개변수(목록)면 그 열에 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanAExpr records the parameters compared with a column: col = $k
// (and <>, <, >, <=, >=), col IN ($k, …), col LIKE $k, col ILIKE $k,
// either side. Other operators (ANY, BETWEEN, arithmetic) are left
// unbound.
func (s *sqlScan) scanAExpr(x *pg.A_Expr) {
	switch x.GetKind() {
	case pg.A_Expr_Kind_AEXPR_IN, pg.A_Expr_Kind_AEXPR_LIKE, pg.A_Expr_Kind_AEXPR_ILIKE:
	case pg.A_Expr_Kind_AEXPR_OP:
		if !compareOp(x.GetName()) {
			return
		}
	default:
		return
	}
	s.bindColumn(x.GetLexpr(), x.GetRexpr())
	s.bindColumn(x.GetRexpr(), x.GetLexpr())
}
