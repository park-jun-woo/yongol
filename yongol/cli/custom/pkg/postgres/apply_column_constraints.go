//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what applyColumnConstraints — 열에 붙은 제약을 차례로 적용한다(DEFAULT 식은 다음 제약 앞까지)
package postgres

import (
	"math"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// applyColumnConstraints applies the inline constraints of column
// t.Columns[idx] in order. Each constraint's text ends where the next one
// starts, which bounds the DEFAULT expression.
func applyColumnConstraints(f *sourceFile, t *schema.Table, idx int, cons []*pg.Node) {
	for i, n := range cons {
		stop := math.MaxInt
		if i+1 < len(cons) {
			stop = int(cons[i+1].GetConstraint().GetLocation())
		}
		applyColumnConstraint(f, t, idx, n.GetConstraint(), stop)
	}
}
