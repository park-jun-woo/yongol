//ff:func feature=postgres type=util control=selection
//ff:what writtenValues — 문장이 열에 써 넣는 값 식(INSERT 값·SELECT 목록·ON CONFLICT SET, UPDATE SET, WITH 멤버 포함)을 모은다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// writtenValues returns the expressions stmt writes into columns: the
// VALUES rows or SELECT list of an INSERT and its ON CONFLICT DO UPDATE
// SET, the SET list of an UPDATE, and those of the WITH members of any
// statement. WHERE, RETURNING and a SELECT result write nothing.
func writtenValues(stmt *pg.Node) []*pg.Node {
	switch s := stmt.GetNode().(type) {
	case *pg.Node_InsertStmt:
		out := selectValues(s.InsertStmt.GetSelectStmt().GetSelectStmt())
		out = append(out, s.InsertStmt.GetOnConflictClause().GetTargetList()...)
		return append(out, cteValues(s.InsertStmt.GetWithClause())...)
	case *pg.Node_UpdateStmt:
		return append(append([]*pg.Node{}, s.UpdateStmt.GetTargetList()...), cteValues(s.UpdateStmt.GetWithClause())...)
	case *pg.Node_DeleteStmt:
		return cteValues(s.DeleteStmt.GetWithClause())
	case *pg.Node_SelectStmt:
		return cteValues(s.SelectStmt.GetWithClause())
	}
	return nil
}
