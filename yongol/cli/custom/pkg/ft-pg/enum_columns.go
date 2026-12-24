//ff:func feature=ftpg type=util control=iteration dimension=1
//ff:what enumColumns — enum CHECK 값이 features 상태 이름을 모두 담는 열들(상태 열 후보 1순위)
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// enumColumns returns the columns of t whose enum CHECK (col IN (...))
// allows every state of states.
func enumColumns(t schema.Table, states []features.State) []schema.Column {
	var out []schema.Column
	for _, c := range t.Columns {
		if vals := columnEnum(t, c.Name); len(vals) > 0 && coversStates(vals, states) {
			out = append(out, c)
		}
	}
	return out
}
