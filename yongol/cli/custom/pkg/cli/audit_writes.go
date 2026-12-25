//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditWrites — 문장과 그 WITH 멤버인 INSERT·UPDATE가 열에 저장하는 값들(다른 문장은 없음)
package cli

import pg "github.com/pganalyze/pg_query_go/v6"

// auditWrites returns what the INSERT or UPDATE n stores, and what the
// INSERT and UPDATE members of its WITH clause store.
func auditWrites(n *pg.Node) []auditWrite {
	ins, upd := n.GetInsertStmt(), n.GetUpdateStmt()
	out := append(auditInsertWrites(ins), auditSetWrites(upd.GetRelation(), upd.GetTargetList())...)
	for _, with := range []*pg.WithClause{ins.GetWithClause(), upd.GetWithClause(), n.GetSelectStmt().GetWithClause(), n.GetDeleteStmt().GetWithClause()} {
		for _, c := range with.GetCtes() {
			out = append(out, auditWrites(c.GetCommonTableExpr().GetCtequery())...)
		}
	}
	return out
}
