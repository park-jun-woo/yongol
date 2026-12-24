//ff:func feature=postgres type=parser control=sequence
//ff:what mergeDelta — ALTER·INDEX·INSERT 조각을 대상 테이블에 덧붙인다(없는 테이블·두 번째 PK는 진단)
package postgres

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mergeDelta appends the columns, keys, indexes, checks and inserts of d
// to the table it targets. A missing target table or a second primary key
// is reported.
func mergeDelta(tables map[string]*schema.Table, d *schema.Table, diags []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	key := tableKey(d.Schema, d.Name)
	t, ok := tables[key]
	ctx := tangine.NewContext()
	ctx.Set("tableFound", ok)
	if score, _ := policy.CheckingPGV001(ctx, nil); score > 0 {
		return append(diags, newDiagnostic(d.Pos, schema.CodeUnknownTable, "table "+key+" is not created by any CREATE TABLE"))
	}
	keyCtx := tangine.NewContext()
	keyCtx.Set("existingKey", len(t.PrimaryKey))
	keyCtx.Set("incomingKey", len(d.PrimaryKey))
	if score, _ := policy.CheckingPGV005(keyCtx, nil); score > 0 {
		diags = append(diags, newDiagnostic(d.Pos, schema.CodeDuplicatePrimaryKey, "table "+key+" already has PRIMARY KEY ("+strings.Join(t.PrimaryKey, ", ")+")"))
	}
	if len(t.PrimaryKey) == 0 {
		t.PrimaryKey = d.PrimaryKey
	}
	t.Columns = append(t.Columns, d.Columns...)
	t.ForeignKeys = append(t.ForeignKeys, d.ForeignKeys...)
	t.Indexes = append(t.Indexes, d.Indexes...)
	t.Checks = append(t.Checks, d.Checks...)
	t.Inserts = append(t.Inserts, d.Inserts...)
	return diags
}
