//ff:func feature=tgmo type=test-helper control=sequence
//ff:what parseDoc — 시험용 TANGDOWN 문서를 한국어로 파싱한다(services/<x>.md는 자원, 더 깊으면 흐름; check 진단이 있으면 실패)
package tgmo

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseDoc parses src as the profile document path in Korean: a file
// directly under services/ is a resource document, a deeper one a flow
// document. It fails the test on a check-level parse diagnostic.
func parseDoc(t *testing.T, path, src string) *tangdown.Document {
	t.Helper()
	kind := tangdown.KindResource
	if strings.Count(path, "/") > 1 {
		kind = tangdown.KindFlow
	}
	d, diags := tangdown.Parse(path, []byte(src), kind, "ko")
	if !diagnostic.Generable(diags) || d.AST == nil {
		t.Fatalf("tangdown parse %s: %v", path, diags)
	}
	return d
}
