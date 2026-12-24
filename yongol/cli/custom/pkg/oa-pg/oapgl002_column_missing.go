//ff:func feature=oapg type=rule control=iteration dimension=3
//ff:what OAPGL-002 — 테이블을 가리키는 스키마에 그 테이블 열(@sensitive·@archived 아님)이 속성으로 없으면 알린다(구 XOD-10)
package oapg

import (
	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgl002ColumnMissing reports every column of a table that a
// components.schemas schema names (tableSchemas) and that is no property
// of the schema. Columns marked -- @sensitive or -- @archived are left
// out: they are kept out of the API on purpose. The finding is at the
// schema.
func oapgl002ColumnMissing(in *input) []finding {
	var out []finding
	for _, ts := range tableSchemas(in, false) {
		props := sortedKeys(ts.Schema.Properties)
		for _, t := range ts.Tables {
			for _, c := range t.Columns {
				ctx := tangine.NewContext()
				ctx.Set("column", c.Name)
				ctx.Set("properties", props)
				ctx.Set("sensitive", c.Sensitive)
				ctx.Set("archived", c.Archived)
				if score, _ := policy.CheckingOAPGL002(ctx, nil); score <= 0 {
					continue
				}
				out = append(out, finding{
					Pos:     propPos(ts.Doc, ts.Schema),
					Message: "column " + t.Name + "." + c.Name + " is no property of schema " + ts.Name,
					Advice:  "add property " + c.Name + " to schema " + ts.Name + ", or mark the column -- @sensitive when the API must not show it",
				})
			}
		}
	}
	return out
}
