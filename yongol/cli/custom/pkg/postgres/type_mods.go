//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what typeMods — 타입 수정자(varchar(n)의 n 등)를 정수 목록으로, 정수가 아니면 진단
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// typeMods returns the integer type modifiers of a type (varchar(255) →
// [255], numeric(10,2) → [10 2]). A modifier that is not an integer
// constant is reported at loc (the type name: an expression modifier has
// no usable start location) and skipped.
func typeMods(f *sourceFile, nodes []*pg.Node, loc int) []int {
	var mods []int
	for _, n := range nodes {
		iv := n.GetAConst().GetIval()
		if iv == nil {
			f.report(loc, schema.CodeUnsupportedClause, "type modifier that is not an integer constant is not supported")
			continue
		}
		mods = append(mods, int(iv.GetIval()))
	}
	return mods
}
