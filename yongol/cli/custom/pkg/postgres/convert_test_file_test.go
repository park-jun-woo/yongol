//ff:func feature=postgres type=test-helper control=sequence
//ff:what convertTestFile — 시험용: SQL 문자열을 Parse·변환해 변환 문맥과 조각 목록을 만든다(주석 표시는 붙이지 않음)
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// convertTestFile parses sql and converts every statement, as parseSource
// does before attachAnnotations.
func convertTestFile(t *testing.T, sql string) (*sourceFile, []fragment) {
	t.Helper()
	f := testFile(t, sql)
	tree, err := pg.Parse(sql)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return f, convertStmts(f, tree.Stmts)
}
