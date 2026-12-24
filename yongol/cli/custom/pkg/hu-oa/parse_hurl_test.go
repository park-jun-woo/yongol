//ff:func feature=huoa type=test-helper control=sequence
//ff:what parseHurl — 시험용 Hurl 원문을 파싱한다(check 진단이 있으면 실패)
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseHurl parses src as the .hurl file path and fails the test on a
// check-level parse diagnostic.
func parseHurl(t *testing.T, path, src string) hurl.File {
	t.Helper()
	f, diags := hurl.Parse(path, []byte(src))
	if !diagnostic.Generable(diags) || f == nil {
		t.Fatalf("hurl parse: %v", diags)
	}
	return *f
}
