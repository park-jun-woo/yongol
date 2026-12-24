//ff:func feature=ftpg type=util control=iteration dimension=1
//ff:what defaultColumns — DEFAULT가 features 상태 이름 하나인 문자열 리터럴인 열들(상태 열 후보 2순위)
package ftpg

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// defaultColumns returns the columns of t whose DEFAULT is a string
// literal naming one of states.
func defaultColumns(t schema.Table, states []features.State) []schema.Column {
	var out []schema.Column
	for _, c := range t.Columns {
		v, ok := stringDefault(c.Default)
		if c.HasDefault && ok && slices.ContainsFunc(states, func(s features.State) bool { return s.Name == v }) {
			out = append(out, c)
		}
	}
	return out
}
