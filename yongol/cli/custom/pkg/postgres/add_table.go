//ff:func feature=postgres type=parser control=sequence
//ff:what addTable — 새 테이블을 등록하고, 같은 테이블이 이미 있으면 중복 진단한다
package postgres

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// addTable registers t, or reports it as a duplicate of the table already
// registered under the same (schema, name); the first definition wins.
func addTable(tables map[string]*schema.Table, t *schema.Table, diags []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	key := tableKey(t.Schema, t.Name)
	prev, ok := tables[key]
	ctx := tangine.NewContext()
	ctx.Set("tableDefined", ok)
	if score, _ := policy.CheckingPGV003(ctx, nil); score > 0 {
		msg := fmt.Sprintf("table %s already created at %s:%d:%d", key, prev.Pos.File, prev.Pos.Line, prev.Pos.Col)
		return append(diags, newDiagnostic(t.Pos, schema.CodeDuplicateTable, msg))
	}
	tables[key] = t
	return diags
}
