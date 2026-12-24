//ff:func feature=tgmo type=util control=sequence
//ff:what queryOpaque — 쿼리에 WITH·FROM 부분 쿼리·함수가 있거나 파싱하지 못하는가(그러면 한정어 없는 열을 풀지 않는다)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryOpaque reports whether an unqualified column of q may name
// something no DDL table holds: q has a WITH member, a subquery or a
// function in FROM, or could not be scanned (scanQuery).
func queryOpaque(q *schema.Query) bool {
	s, _, ok := scanQuery(q)
	return !ok || s.Opaque
}
