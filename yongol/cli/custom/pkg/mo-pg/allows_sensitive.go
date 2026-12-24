//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what allowsSensitive — 쿼리에 면제 주석 -- +allow-sensitive가 있는지
package mopg

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// allowsSensitive reports whether a comment of q holds the marker
// +allow-sensitive (GRAMMAR_MODELS.md: exemption markers are comments
// under the name comment, read by the checks).
func allowsSensitive(q schema.Query) bool {
	for _, c := range q.Comments {
		body := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(c.Text, "--"), "/*"), "*/")
		if slices.Contains(strings.Fields(body), "+allow-sensitive") {
			return true
		}
	}
	return false
}
