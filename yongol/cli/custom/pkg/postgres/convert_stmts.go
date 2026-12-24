//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what convertStmts — pg_query 문장 목록을 조각 목록으로 바꾼다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// convertStmts converts every parsed statement of a file, in order.
func convertStmts(f *sourceFile, stmts []*pg.RawStmt) []fragment {
	frags := make([]fragment, 0, len(stmts))
	for _, raw := range stmts {
		frags = append(frags, convertStmt(f, raw))
	}
	return frags
}
