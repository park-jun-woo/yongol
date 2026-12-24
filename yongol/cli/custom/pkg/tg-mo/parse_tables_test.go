//ff:func feature=tgmo type=test-helper control=sequence
//ff:what parseTables — 시험용 DDL 파일을 테이블로 파싱한다(check 수준 진단이 있으면 실패)
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseTables parses src as the DDL file at path and fails the test on a
// check-level diagnostic.
func parseTables(t *testing.T, path, src string) []schema.Table {
	t.Helper()
	ts, diags := postgres.ParseFile(path, []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("%s: %v", path, diags)
	}
	return ts
}
