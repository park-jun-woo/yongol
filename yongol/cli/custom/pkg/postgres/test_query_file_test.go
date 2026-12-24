//ff:func feature=postgres type=test-helper control=sequence
//ff:what testQueryFile — 시험용: 쿼리 SQL 문자열로 토큰·sqlc 표기까지 채운 쿼리 변환 문맥과 Parse 결과를 만든다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// testQueryFile returns the query conversion context for sql, as
// parseQuerySource builds it before convertQueries, and the parsed
// statements of the rewritten text.
func testQueryFile(t *testing.T, sql string) (*queryFile, []*pg.RawStmt) {
	t.Helper()
	qf := &queryFile{sourceFile: testFile(t, sql), embeds: map[int]bool{}, headers: map[int]bool{}}
	qf.refs = findSQLCRefs(qf)
	tree, err := pg.Parse(rewriteRefs(sql, qf.refs))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return qf, tree.Stmts
}
