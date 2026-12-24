//ff:func feature=postgres type=test-helper control=sequence
//ff:what testFile — 시험용: SQL 문자열로 토큰까지 채운 변환 문맥을 만든다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// testFile returns a conversion context for sql with its scan tokens
// loaded, as parseSource would build it.
func testFile(t *testing.T, sql string) *sourceFile {
	t.Helper()
	f := newSourceFile("t.sql", sql)
	scan, err := pg.Scan(sql)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	f.tokens = scan.Tokens
	return f
}
