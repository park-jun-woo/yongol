//ff:func feature=postgres type=parser control=sequence
//ff:what selectQueryStmt — SELECT(집합 연산이면 맨 왼쪽 SELECT 기준)를 QueryStmt로
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// selectQueryStmt converts a SELECT. For UNION / INTERSECT / EXCEPT the
// leftmost SELECT names the result columns, so From, Where, Values and
// Columns come from it; LIMIT belongs to the whole operation.
func selectQueryStmt(qf *queryFile, s *pg.SelectStmt) schema.QueryStmt {
	left := leftmostSelect(s)
	return schema.QueryStmt{
		Kind:    schema.StmtSelect,
		From:    fromTables(qf.sourceFile, left.FromClause),
		SetOp:   setOpName(s.Op),
		Values:  len(left.ValuesLists) > 0,
		Where:   left.WhereClause != nil,
		Limit:   s.LimitCount != nil,
		Columns: resultColumns(qf, left.TargetList),
	}
}
