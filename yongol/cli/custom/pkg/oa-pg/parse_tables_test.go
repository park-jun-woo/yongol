//ff:func feature=oapg type=test-helper control=sequence
//ff:what parseTables — 시험용 DDL 원문을 파싱한다(check 진단이 있으면 실패)
package oapg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseTables parses src as the DDL file path and fails the test on a
// check-level parse diagnostic.
func parseTables(t *testing.T, path, src string) []schema.Table {
	t.Helper()
	tables, diags := postgres.ParseFile(path, []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("ddl parse: %v", diags)
	}
	return tables
}
