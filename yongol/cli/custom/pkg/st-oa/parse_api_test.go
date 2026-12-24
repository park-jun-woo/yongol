//ff:func feature=stoa type=test-helper control=sequence
//ff:what parseAPI — 시험용 OpenAPI 원문을 파싱한다(check 진단이 있으면 실패)
package stoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseAPI parses src as api/openapi.yaml and fails the test on a
// check-level parse diagnostic.
func parseAPI(t *testing.T, src string) *openapi.Document {
	t.Helper()
	d, diags := openapi.Parse("api/openapi.yaml", []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("openapi parse: %v", diags)
	}
	return d
}
