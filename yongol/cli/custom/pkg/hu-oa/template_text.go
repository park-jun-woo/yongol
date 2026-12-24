//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what templateText — 자리표시자가 없는 틀의 글자와 참(자리표시자가 있으면 거짓)
package huoa

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

// templateText returns the text of t when it holds no placeholder; with a
// placeholder the text is not known before the test runs (false).
func templateText(t hurl.Template) (string, bool) {
	var b strings.Builder
	for _, p := range t.Parts {
		if p.Placeholder != nil {
			return "", false
		}
		b.WriteString(p.Text)
	}
	return b.String(), true
}
