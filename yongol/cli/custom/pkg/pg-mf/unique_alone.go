//ff:func feature=pgmf type=util control=iteration dimension=1
//ff:what uniqueAlone — 열 하나만으로 유일한지(그 열만의 기본 키, 또는 조건 없는 UNIQUE)
package pgmf

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func uniqueAlone(t schema.Table, column string) bool {
	if slices.Equal(t.PrimaryKey, []string{column}) {
		return true
	}
	for _, x := range t.Indexes {
		if x.Unique && x.Where == "" && len(x.Parts) == 1 && x.Parts[0].Column == column {
			return true
		}
	}
	return false
}
