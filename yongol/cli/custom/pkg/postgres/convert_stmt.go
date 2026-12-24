//ff:func feature=postgres type=parser control=selection
//ff:what convertStmt — 문장 종류별 변환기로 보내고, 지원하지 않는 종류는 진단한다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertStmt converts one statement. Statement kinds other than CREATE
// TABLE, ALTER TABLE, CREATE INDEX and INSERT are reported, not dropped.
func convertStmt(f *sourceFile, raw *pg.RawStmt) fragment {
	start, end := stmtSpan(f, raw)
	switch n := raw.Stmt.Node.(type) {
	case *pg.Node_CreateStmt:
		return convertCreate(f, n.CreateStmt, start, end)
	case *pg.Node_AlterTableStmt:
		return convertAlter(f, n.AlterTableStmt, start, end)
	case *pg.Node_IndexStmt:
		return convertIndex(f, n.IndexStmt, start, end)
	case *pg.Node_InsertStmt:
		return convertInsert(f, n.InsertStmt, start, end)
	}
	kind := nodeKind(raw.Stmt)
	f.report(start, schema.CodeUnsupportedStatement, "unsupported statement "+kind+": the DDL may only hold CREATE TABLE, ALTER TABLE ... ADD, CREATE INDEX and INSERT")
	return fragment{elems: []element{{start: start, end: end, what: kind + " statement"}}}
}
