//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what parseSources — 파일마다 조각을 만들고 모두 모아 테이블로 합친다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseSources converts every source in order and merges the fragments of
// all of them into tables.
func parseSources(srcs []source) ([]schema.Table, []diagnostic.Diagnostic) {
	var frags []fragment
	var diags []diagnostic.Diagnostic
	for _, s := range srcs {
		fr, d := parseSource(s)
		frags = append(frags, fr...)
		diags = append(diags, d...)
	}
	tables, d := mergeFragments(frags)
	return tables, append(diags, d...)
}
