//ff:func feature=tgmo type=test-helper control=sequence
//ff:what parseQueries — 시험용 모델 쿼리 원문을 파싱한다(MOV-006 밖의 check 진단이 있으면 실패)
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseQueries parses src as the model query file path and fails the test
// on a check-level parse diagnostic other than MOV-006: the tests also
// cover how the rules treat a $N query, which the model check rejects
// before the cross check runs.
func parseQueries(t *testing.T, path, src string) []schema.Query {
	t.Helper()
	queries, diags := postgres.ParseQueryFile(path, []byte(src))
	if !diagnostic.Generable(slices.DeleteFunc(slices.Clone(diags), func(d diagnostic.Diagnostic) bool { return d.Code == schema.CodeQueryPositional })) {
		t.Fatalf("query parse: %v", diags)
	}
	return queries
}
