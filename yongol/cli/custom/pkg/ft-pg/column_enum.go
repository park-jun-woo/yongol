//ff:func feature=ftpg type=util control=iteration dimension=1
//ff:what columnEnum — 테이블 enum CHECK(col IN (...)) 중 열 col의 값들
package ftpg

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// columnEnum returns the values of the enum CHECKs (column IN (...)) of t
// on column col, in source order; nil when there is none.
func columnEnum(t schema.Table, col string) []string {
	var out []string
	for _, c := range t.Checks {
		if strings.EqualFold(c.Column, col) {
			out = append(out, c.Values...)
		}
	}
	return out
}
