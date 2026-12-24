//ff:func feature=mopg type=test-helper control=sequence
//ff:what parseQueries — 시험용 모델 쿼리 원문을 파싱한다(check 진단이 있으면 실패)
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseQueries parses src as the model query file path and fails the test
// on a check-level parse diagnostic.
func parseQueries(t *testing.T, path, src string) []schema.Query {
	t.Helper()
	queries, diags := postgres.ParseQueryFile(path, []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("query parse: %v", diags)
	}
	return queries
}
