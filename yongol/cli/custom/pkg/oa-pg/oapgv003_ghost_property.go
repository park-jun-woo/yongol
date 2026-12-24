//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what OAPGV-003 — 테이블을 가리키는 스키마의 속성이 같은 이름 테이블 어디에도 열로 없으면 진단한다(구 XDO-9)
package oapg

import (
	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgv003GhostProperty reports every property of a components.schemas
// schema naming a DDL table (tableSchemas) that is a column of none of
// the tables of that name. A property written as a $ref counts too; its
// position is then the schema's.
func oapgv003GhostProperty(in *input) []finding {
	var out []finding
	for _, ts := range tableSchemas(in, false) {
		columns := columnNames(ts.Tables)
		for _, prop := range sortedKeys(ts.Schema.Properties) {
			ctx := tangine.NewContext()
			ctx.Set("property", prop)
			ctx.Set("columns", columns)
			if score, _ := policy.CheckingOAPGV003(ctx, nil); score <= 0 {
				continue
			}
			pos := propPos(ts.Doc, ts.Schema)
			if p := ts.Schema.Properties[prop]; p != nil && p.Ref == "" && p.Value != nil {
				pos = propPos(ts.Doc, p.Value)
			}
			table := ts.Tables[0].Name
			out = append(out, finding{
				Pos:     pos,
				Message: "schema " + ts.Name + " property " + prop + " is no column of table " + table,
				Advice:  "drop " + prop + " from schema " + ts.Name + " or add column " + prop + " to table " + table + "; a shape that is not a row of " + table + " takes a name that names no table",
			})
		}
	}
	return out
}
