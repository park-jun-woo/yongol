//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditInsertWrites — 열을 적은 INSERT의 VALUES 행·SELECT 목록과 ON CONFLICT SET이 열에 저장하는 값들
package cli

import pg "github.com/pganalyze/pg_query_go/v6"

// auditInsertWrites returns what x stores: every VALUES row, or the
// result list of a plain SELECT (a UNION, INTERSECT or EXCEPT has no list
// of its own), by position in the written column list, and the
// assignments of ON CONFLICT DO UPDATE. x may be nil.
func auditInsertWrites(x *pg.InsertStmt) []auditWrite {
	sel := x.GetSelectStmt().GetSelectStmt()
	var out []auditWrite
	for _, row := range sel.GetValuesLists() {
		out = append(out, auditRowWrites(x, row.GetList().GetItems())...)
	}
	var values []*pg.Node
	for _, t := range sel.GetTargetList() {
		values = append(values, t.GetResTarget().GetVal())
	}
	out = append(out, auditRowWrites(x, values)...)
	return append(out, auditSetWrites(x.GetRelation(), x.GetOnConflictClause().GetTargetList())...)
}
