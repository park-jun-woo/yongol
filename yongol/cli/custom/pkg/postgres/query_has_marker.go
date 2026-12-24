//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what queryHasMarker — 쿼리 주석 가운데 면제 표시(예: +no-pagination) 낱말이 있는지
package postgres

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// queryHasMarker reports whether a comment of q holds marker as a word
// (GRAMMAR_MODELS.md: exemption markers are comments under the name
// comment, read by the checks).
func queryHasMarker(q schema.Query, marker string) bool {
	for _, c := range q.Comments {
		body := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(c.Text, "--"), "/*"), "*/")
		if slices.Contains(strings.Fields(body), marker) {
			return true
		}
	}
	return false
}
