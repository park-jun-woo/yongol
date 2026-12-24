//ff:func feature=huoa type=test-helper control=sequence
//ff:what testRequest — 시험용 Hurl 요청 원문 하나를 파싱해 첫 항목을 돌려준다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

// testRequest parses src as tests/a.hurl and returns its first entry.
func testRequest(t *testing.T, src string) hurl.Entry {
	t.Helper()
	f := parseHurl(t, "tests/a.hurl", src)
	if len(f.Entries) == 0 {
		t.Fatalf("no entry: %s", src)
	}
	return f.Entries[0]
}
