//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what foreignKeyTarget — 열이 외래키 열이면 그 외래키가 가리키는 테이블 이름, 아니면 ""
package postgres

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// foreignKeyTarget returns the referenced table of the first foreign key
// of t that column belongs to, or "" when column is in no foreign key.
func foreignKeyTarget(t *schema.Table, column string) string {
	for _, fk := range t.ForeignKeys {
		if slices.Contains(fk.Columns, column) {
			return fk.RefTable
		}
	}
	return ""
}
