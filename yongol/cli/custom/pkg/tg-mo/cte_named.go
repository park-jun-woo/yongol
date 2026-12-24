//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what cteNamed — 이름이 쿼리의 WITH 멤버 이름인가(그러면 DDL 테이블이 아니다)
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// cteNamed reports whether name is a WITH member of q: a reference to it
// is not a DDL table.
func cteNamed(q *schema.Query, name string) bool {
	for _, c := range q.With {
		if strings.EqualFold(c.Name, name) {
			return true
		}
	}
	return false
}
