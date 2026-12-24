//ff:func feature=csst type=test-helper control=sequence
//ff:what parseStyle — 시험용 style.css 원문을 파싱한다(check 진단이 있으면 실패)
package csst

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseStyle parses src as the app's style.css and fails the test on a
// check-level parse diagnostic.
func parseStyle(t *testing.T, src string) *style.Sheet {
	t.Helper()
	s, diags := style.Parse("style.css", []byte(src))
	if !diagnostic.Generable(diags) {
		t.Fatalf("style parse: %v", diags)
	}
	return s
}
