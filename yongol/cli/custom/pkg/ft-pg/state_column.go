//ff:func feature=ftpg type=rule control=iteration dimension=2
//ff:what stateDefaultViolation — CHECK와 DEFAULT 후보를 모두 관측하고 FTPGV-003이 지목한 위반 열을 반환한다
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/ft-pg/internal/ftpg"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func stateDefaultViolation(t schema.Table, states []features.State) (schema.Column, bool) {
	checks, defaults := enumColumns(t, states), defaultColumns(t, states)
	for _, source := range []struct {
		name    string
		columns []schema.Column
	}{{"CHECK", checks}, {"DEFAULT", defaults}} {
		for _, c := range source.columns {
			v, lit := stringDefault(c.Default)
			ctx := tangine.NewContext()
			ctx.Set("source", source.name)
			ctx.Set("candidateCount", len(source.columns))
			ctx.Set("checkCount", len(checks))
			ctx.Set("stateCount", len(states))
			ctx.Set("firstState", states[0].Name)
			ctx.Set("defaultValue", v)
			ctx.Set("literal", lit)
			ctx.Set("hasDefault", c.HasDefault)
			if score, _ := policy.CheckingFTPGV003(ctx, nil); score <= 0 {
				continue
			}
			return c, true
		}
	}
	return schema.Column{}, false
}
