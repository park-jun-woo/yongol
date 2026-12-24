//ff:func feature=postgres type=test-helper control=sequence
//ff:what testStmt — 시험용: SQL 문자열의 첫 문장 AST와 변환 문맥을 만든다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// testStmt parses sql and returns its conversion context and first
// statement.
func testStmt(t *testing.T, sql string) (*sourceFile, *pg.RawStmt) {
	t.Helper()
	f := testFile(t, sql)
	tree, err := pg.Parse(sql)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return f, tree.Stmts[0]
}
