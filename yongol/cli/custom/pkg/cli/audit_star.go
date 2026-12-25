//ff:func feature=cli type=util control=sequence
//ff:what auditStar — 결과 식이 여러 열로 펼쳐지는 *(t.*, (행).*)인가
package cli

import (
	"slices"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// auditStar reports whether n is a star: *, t.* or (row).*.
func auditStar(n *pg.Node) bool {
	parts := slices.Concat(n.GetColumnRef().GetFields(), n.GetAIndirection().GetIndirection())
	return slices.ContainsFunc(parts, func(p *pg.Node) bool { return p.GetAStar() != nil })
}
