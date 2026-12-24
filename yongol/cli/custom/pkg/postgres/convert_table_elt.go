//ff:func feature=postgres type=parser control=selection
//ff:what convertTableElt — 열 정의·테이블 제약 하나를 넣고, 그 밖(LIKE 등)은 진단한다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertTableElt adds one CREATE TABLE element to t. Elements other than
// column definitions and constraints (LIKE ...) are reported.
func convertTableElt(f *sourceFile, t *schema.Table, n *pg.Node, stmtStart int) (element, bool) {
	switch e := n.Node.(type) {
	case *pg.Node_ColumnDef:
		return addColumn(f, t, e.ColumnDef), true
	case *pg.Node_Constraint:
		return addTableConstraint(f, t, e.Constraint), true
	}
	f.report(stmtStart, schema.CodeUnsupportedClause, nodeKind(n)+" in CREATE TABLE "+t.Name+" is not supported")
	return element{}, false
}
