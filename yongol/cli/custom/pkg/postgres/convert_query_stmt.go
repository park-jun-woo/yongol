//ff:func feature=postgres type=parser control=selection
//ff:what convertQueryStmt — SELECT·INSERT·UPDATE·DELETE 노드를 QueryStmt로(그 밖 종류는 false)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertQueryStmt converts a query statement node; Pos is left to the
// caller. Any other statement kind returns false.
func convertQueryStmt(qf *queryFile, n *pg.Node) (schema.QueryStmt, bool) {
	switch s := n.GetNode().(type) {
	case *pg.Node_SelectStmt:
		return selectQueryStmt(qf, s.SelectStmt), true
	case *pg.Node_InsertStmt:
		return schema.QueryStmt{Kind: schema.StmtInsert, Target: queryTableRef(qf.sourceFile, s.InsertStmt.Relation),
			Columns: resultColumns(qf, s.InsertStmt.ReturningList)}, true
	case *pg.Node_UpdateStmt:
		u := s.UpdateStmt
		return schema.QueryStmt{Kind: schema.StmtUpdate, Target: queryTableRef(qf.sourceFile, u.Relation),
			From: fromTables(qf.sourceFile, u.FromClause), Where: u.WhereClause != nil, Columns: resultColumns(qf, u.ReturningList)}, true
	case *pg.Node_DeleteStmt:
		d := s.DeleteStmt
		return schema.QueryStmt{Kind: schema.StmtDelete, Target: queryTableRef(qf.sourceFile, d.Relation),
			From: fromTables(qf.sourceFile, d.UsingClause), Where: d.WhereClause != nil, Columns: resultColumns(qf, d.ReturningList)}, true
	}
	return schema.QueryStmt{}, false
}
