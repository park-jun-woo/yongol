//ff:func feature=oatg type=test-helper control=sequence
//ff:what parseDoc — 시험용 TANGDOWN 흐름 문서를 한국어로 파싱한다(check 진단이 있거나 AST가 없으면 실패)
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseDoc parses src as the flow document path in Korean and fails the
// test on a check-level parse diagnostic.
func parseDoc(t *testing.T, path, src string) *tangdown.Document {
	t.Helper()
	d, diags := tangdown.Parse(path, []byte(src), tangdown.KindFlow, "ko")
	if !diagnostic.Generable(diags) || d.AST == nil {
		t.Fatalf("tangdown parse %s: %v", path, diags)
	}
	return d
}
