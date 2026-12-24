//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what markPrimaryKey — 기본키 열을 NOT NULL로 하고, 없는 열이면 진단한다
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// markPrimaryKey sets NotNull on every primary key column, as PostgreSQL
// does, and reports key names that are not columns of t.
func markPrimaryKey(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, name := range t.PrimaryKey {
		col := t.Column(name)
		ctx := tangine.NewContext()
		ctx.Set("columnFound", col != nil)
		if score, _ := policy.CheckingPGV002(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(t.Pos, schema.CodeUnknownColumn, "PRIMARY KEY column "+name+" is not a column of table "+t.Name))
			continue
		}
		col.NotNull = true
	}
	return diags
}
