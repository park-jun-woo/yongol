//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkColumnNullability — NOT NULL도 -- @nullable도 아닌 열을 진단한다(PGV-009, 외래키 열은 그렇다고 적는다)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkColumnNullability reports every column of t that is neither NOT
// NULL (constraint, primary key, identity, serial: Column.NotNull, so it
// runs after markPrimaryKey) nor marked @nullable. A foreign key column
// says so in the message.
func checkColumnNullability(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, c := range t.Columns {
		ctx := tangine.NewContext()
		ctx.Set("notNull", c.NotNull)
		ctx.Set("nullable", c.Nullable)
		if score, _ := policy.CheckingPGV009(ctx, nil); score <= 0 {
			continue
		}
		what := "column " + c.Name
		if ref := foreignKeyTarget(t, c.Name); ref != "" {
			what = "foreign key column " + c.Name + " (to " + ref + ")"
		}
		diags = append(diags, newDiagnostic(c.Pos, schema.CodeColumnNullability, what+" of table "+t.Name+" is neither NOT NULL nor marked -- @nullable"))
	}
	return diags
}
