//ff:func feature=postgres type=parser control=sequence
//ff:what convertQuery — 문장 하나를 name 주석·문장 종류·WITH·결과 열·매개변수·테이블·주석과 함께 쿼리로 바꾼다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertQuery converts one statement. Without a usable name comment, or
// when it is not SELECT/INSERT/UPDATE/DELETE, it is reported and yields
// no query. prev names the query just before it in the file, if any.
func convertQuery(qf *queryFile, raw *pg.RawStmt, prev string) (schema.Query, bool) {
	start, end := stmtSpan(qf.sourceFile, raw)
	h := readNameHeader(qf, int(raw.StmtLocation), end)
	if !h.seen {
		reportNoName(qf, start, prev)
	}
	if !h.ok {
		return schema.Query{}, false
	}
	stmt, ok := convertQueryStmt(qf, raw.Stmt)
	if !ok {
		qf.report(start, schema.CodeQueryUnsupported, "unsupported statement "+nodeKind(raw.Stmt)+": a sqlc query file may only hold SELECT, INSERT, UPDATE and DELETE (DDL belongs in the schema files)")
		return schema.Query{}, false
	}
	stmt.Pos = qf.pos(start)
	reportTimeText(qf, h.name, raw.Stmt)
	return schema.Query{
		Name:     h.name,
		Cmd:      h.cmd,
		Pos:      qf.pos(h.offset),
		SQL:      qf.text[start:end],
		Comments: queryComments(qf, int(raw.StmtLocation), end),
		Params:   queryParams(qf, start, end),
		Tables:   allTableRefs(qf.sourceFile, raw.Stmt),
		With:     convertCTEs(qf, withClause(raw.Stmt)),
		Stmt:     stmt,
	}, true
}
