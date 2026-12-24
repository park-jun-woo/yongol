//ff:func feature=postgres type=parser control=sequence
//ff:what reportMissingSemicolon — 마지막 문장 뒤에 ;이 없으면 진단한다(sqlc가 거부)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// reportMissingSemicolon reports a last statement with no ";" after it:
// sqlc rejects it ("missing semicolon at end of file"). Earlier
// statements are always terminated, or the parser would have joined them.
func reportMissingSemicolon(qf *queryFile, stmts []*pg.RawStmt) {
	if len(stmts) == 0 {
		return
	}
	_, end := stmtSpan(qf.sourceFile, stmts[len(stmts)-1])
	if qf.findToken(qf.tokenAt(end), pg.Token_ASCII_59) < len(qf.tokens) {
		return
	}
	qf.report(end, schema.CodeQueryNoSemicolon, "the last statement is not terminated by \";\": sqlc rejects it (missing semicolon at end of file)")
}
