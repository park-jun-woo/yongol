//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkSensitiveNames — 이름이 민감해 보이는데 -- @sensitive도 -- @nosensitive도 없는 열을 진단한다(PGL-001, lint)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSensitiveNames reports every column of t whose name holds a
// sensitive word (sensitiveWord) and that is marked neither @sensitive
// nor @nosensitive.
func checkSensitiveNames(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, c := range t.Columns {
		w := sensitiveWord(c.Name)
		ctx := tangine.NewContext()
		ctx.Set("sensitiveWord", w)
		ctx.Set("sensitive", c.Sensitive)
		ctx.Set("noSensitive", c.NoSensitive)
		if score, _ := policy.CheckingPGL001(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(c.Pos, schema.CodeSensitiveName, "column "+c.Name+" of table "+t.Name+" looks sensitive ("+w+") but is marked neither -- @sensitive nor -- @nosensitive"))
		}
	}
	return diags
}
