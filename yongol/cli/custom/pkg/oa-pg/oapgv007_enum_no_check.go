//ff:func feature=oapg type=rule control=iteration dimension=1
//ff:what OAPGV-007 — 요청 본문 $ref 스키마에서 enum을 적은 속성의 열에 CHECK (열 IN (...))가 없으면 진단한다(구 XDO-78)
package oapg

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgv007EnumNoCheck reports every property of a request body schema
// (requestColumnProps) that declares an enum (null left out) while its
// column has no CHECK (col IN (...)) constraint, so the database takes
// any value.
func oapgv007EnumNoCheck(in *input) []finding {
	var out []finding
	for _, cp := range requestColumnProps(in) {
		enum := enumTexts(cp.S)
		ctx := tangine.NewContext()
		ctx.Set("enumCount", len(enum))
		ctx.Set("checkCount", len(checkIns(cp.Table, cp.Column.Name)))
		if score, _ := policy.CheckingOAPGV007(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     propPos(cp.Doc, cp.S),
			Message: "schema " + cp.Schema + " property " + cp.Prop + " has enum [" + strings.Join(enum, ", ") + "], but column " + cp.Table.Name + "." + cp.Column.Name + " has no CHECK (" + cp.Column.Name + " IN (...))",
			Advice:  "add CHECK (" + cp.Column.Name + " IN ('" + strings.Join(enum, "', '") + "')) to the column so the database keeps the same values",
		})
	}
	return out
}
