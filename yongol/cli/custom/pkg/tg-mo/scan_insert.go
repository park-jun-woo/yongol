//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.scanInsert — INSERT의 VALUES·SELECT 목록 자리의 매개변수를 같은 자리 열에 묶고 ON CONFLICT SET도 묶는다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// scanInsert records the parameters of INSERT INTO rel (cols) VALUES
// (…) or SELECT …: the i-th value is typed after the i-th column. An
// INSERT without a column list is left unbound. The ON CONFLICT DO
// UPDATE assignments are scanTargets of rel.
func (s *sqlScan) scanInsert(x *pg.InsertStmt) {
	var cols []string
	for _, c := range x.GetCols() {
		cols = append(cols, c.GetResTarget().GetName())
	}
	sel := x.GetSelectStmt().GetSelectStmt()
	for _, row := range sel.GetValuesLists() {
		s.bindRow(x.GetRelation(), cols, row.GetList().GetItems())
	}
	var vals []*pg.Node
	for _, t := range sel.GetTargetList() {
		vals = append(vals, t.GetResTarget().GetVal())
	}
	s.bindRow(x.GetRelation(), cols, vals)
	s.scanTargets(x.GetRelation(), x.GetOnConflictClause().GetTargetList())
}
