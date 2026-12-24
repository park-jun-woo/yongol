//ff:func feature=csst type=test-helper control=sequence
//ff:what checkSource — codes.yaml 예시 한 덩어리를 "<!-- frontend -->" 줄에서 나눠 앱의 style.css와 프런트 폴더로 읽고 Check한다
package csst

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource splits an example of codes.yaml at its "<!-- frontend -->"
// line into the app's style.css and the frontend directory of the app's
// site, parses both and runs Check.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	css, front, ok := strings.Cut(src, "<!-- frontend -->\n")
	if !ok {
		t.Fatalf("example has no \"<!-- frontend -->\" line:\n%s", src)
	}
	set := &style.Set{Shared: parseStyle(t, css)}
	return Check(set, map[string]*stml.Site{"app": parseSite(t, front)})
}
