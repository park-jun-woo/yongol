//ff:func feature=tgmo type=test-helper control=sequence
//ff:what parseAPI — 시험용 OpenAPI 문서를 파싱한다(check 수준 진단이 있으면 실패)
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseAPI parses src as the OpenAPI document at path and fails the test
// on a check-level diagnostic.
func parseAPI(t *testing.T, path, src string) *openapi.Document {
	t.Helper()
	d, diags := openapi.Parse(path, []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("%s: %v", path, diags)
	}
	return d
}
