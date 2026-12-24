//ff:func feature=postgres type=parser control=selection
//ff:what withClause — 문장의 WITH 절(없으면 nil)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// withClause returns the WITH clause of a query statement, or nil.
func withClause(n *pg.Node) *pg.WithClause {
	switch s := n.GetNode().(type) {
	case *pg.Node_SelectStmt:
		return s.SelectStmt.WithClause
	case *pg.Node_InsertStmt:
		return s.InsertStmt.WithClause
	case *pg.Node_UpdateStmt:
		return s.UpdateStmt.WithClause
	case *pg.Node_DeleteStmt:
		return s.DeleteStmt.WithClause
	}
	return nil
}
