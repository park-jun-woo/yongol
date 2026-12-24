//ff:func feature=postgres type=parser control=sequence
//ff:what stmtSpan — 문장의 첫 토큰 시작과 마지막 토큰 끝(앞 주석·끝 ; 제외)
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// stmtSpan returns the byte span of a statement from its first keyword
// to the end of its last token. pg_query's StmtLocation includes the
// whitespace and comments before the statement, and StmtLen 0 means "to
// the end of the input"; both are trimmed here.
func stmtSpan(f *sourceFile, raw *pg.RawStmt) (start, end int) {
	limit := len(f.text)
	if raw.StmtLen > 0 {
		limit = int(raw.StmtLocation + raw.StmtLen)
	}
	first := f.tokenAt(int(raw.StmtLocation))
	start = len(f.text)
	if first < len(f.tokens) {
		start = int(f.tokens[first].Start)
	}
	return start, f.lastTokenEnd(limit)
}
