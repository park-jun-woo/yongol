//ff:func feature=oatg type=test-helper control=iteration dimension=1
//ff:what parseAPI — 시험용 OpenAPI 원문을 파싱한다(오류 응답 본문 OAV-006·007 밖의 check 진단이 있으면 실패)
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseAPI parses src as api/openapi.yaml and fails the test on a
// check-level parse diagnostic. The error response body codes OAV-006
// and OAV-007 are let through: the OATGV-004 tests need an error
// response without application/json content, and Check reads such a
// document without trouble.
func parseAPI(t *testing.T, src string) *openapi.Document {
	t.Helper()
	d, diags := openapi.Parse("api/openapi.yaml", []byte(src))
	var rest []diagnostic.Diagnostic
	for _, x := range diags {
		if x.Code != openapi.CodeErrorBodyMissing && x.Code != openapi.CodeErrorBodyFields {
			rest = append(rest, x)
		}
	}
	if !diagnostic.Generable(rest) {
		t.Fatalf("openapi parse: %v", rest)
	}
	return d
}
