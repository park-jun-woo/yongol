//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what indexColumns — 인덱스 키 중 열 이름인 것들
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// indexColumns returns the column names of the plain-column keys of ix.
func indexColumns(ix schema.Index) []string {
	var out []string
	for _, p := range ix.Parts {
		if p.Column != "" {
			out = append(out, p.Column)
		}
	}
	return out
}
