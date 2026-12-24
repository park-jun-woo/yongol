//ff:func feature=postgres type=rule control=iteration dimension=2
//ff:what checkZeroDefaults — DEFAULT 0인 한 열 외래키가 가리키는 테이블에 그 열 값 0을 넣는 INSERT가 없으면 진단한다(PGV-010)
package postgres

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkZeroDefaults reports every single-column foreign key whose column
// has DEFAULT 0 when the referenced table (among tables) has no INSERT
// of the row 0. The referenced column is the one REFERENCES names, or the
// referenced table's one-column primary key; a referenced table outside
// tables (another file, checked alone) is not checked.
func checkZeroDefaults(tables []schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for i := range tables {
		t := &tables[i]
		for _, fk := range t.ForeignKeys {
			if len(fk.Columns) != 1 {
				continue
			}
			c := t.Column(fk.Columns[0])
			if c == nil {
				continue
			}
			at := slices.IndexFunc(tables, func(r schema.Table) bool { return r.Schema == fk.RefSchema && r.Name == fk.RefTable })
			if at < 0 {
				continue
			}
			ref := &tables[at]
			refCol := zeroRefColumn(fk, ref)
			ctx := tangine.NewContext()
			ctx.Set("default", c.Default)
			ctx.Set("refColumn", refCol)
			ctx.Set("zeroRow", refCol != "" && slices.ContainsFunc(ref.Inserts, func(in schema.Insert) bool { return insertHasZero(in.SQL, ref, refCol) }))
			if score, _ := policy.CheckingPGV010(ctx, nil); score <= 0 {
				continue
			}
			diags = append(diags, newDiagnostic(c.Pos, schema.CodeZeroDefaultNoRow, "column "+c.Name+" of table "+t.Name+" has DEFAULT 0 and references "+ref.Name+", which has no INSERT of the row "+refCol+" = 0"))
		}
	}
	return diags
}
