//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what sensitiveColumns — DDL 테이블의 @sensitive 열 이름(정의 순)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// sensitiveColumns returns the names of the columns of t marked
// @sensitive, in definition order.
func sensitiveColumns(t *schema.Table) []string {
	var out []string
	for _, c := range t.Columns {
		if c.Sensitive {
			out = append(out, c.Name)
		}
	}
	return out
}
