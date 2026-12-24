//ff:func feature=ftmf type=test-helper control=sequence
//ff:what parseFeatures — 시험용 features 카탈로그 원문을 파싱한다(check 진단이 있으면 실패)
package ftmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseFeatures parses src as the features catalog at path and fails the
// test on a check-level parse diagnostic.
func parseFeatures(t *testing.T, path, src string) *features.Document {
	t.Helper()
	f, diags := features.Parse(path, []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("features parse: %v", diags)
	}
	return f
}
