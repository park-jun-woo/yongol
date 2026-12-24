//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what OAPGV-005 — 요청 본문 $ref 스키마에서 CHECK (열 IN (...)) 열의 속성에 enum이 없거나 enum 값 모음이 CHECK 값 모음과 다르면 진단한다(구 XDO-68·XDO-69)
package oapg

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgv005CheckEnum reports every property of a request body schema
// (requestColumnProps) whose column has a CHECK (col IN (...)) constraint
// and that declares no enum, or an enum whose value set (null left out)
// differs from the constraint's.
func oapgv005CheckEnum(in *input) []finding {
	var out []finding
	for _, cp := range requestColumnProps(in) {
		enum := enumTexts(cp.S)
		for _, values := range checkIns(cp.Table, cp.Column.Name) {
			ctx := tangine.NewContext()
			ctx.Set("enum", canonicalSet(enum))
			ctx.Set("checks", canonicalSet(values))
			if score, _ := policy.CheckingOAPGV005(ctx, nil); score <= 0 {
				continue
			}
			got := "no enum"
			if len(enum) > 0 {
				got = "enum [" + strings.Join(enum, ", ") + "]"
			}
			out = append(out, finding{
				Pos:     propPos(cp.Doc, cp.S),
				Message: "schema " + cp.Schema + " property " + cp.Prop + " has " + got + ", but column " + cp.Table.Name + "." + cp.Column.Name + " allows only CHECK IN (" + strings.Join(values, ", ") + ")",
				Advice:  "give the property enum: [" + strings.Join(values, ", ") + "], or change the CHECK to the values the API takes",
			})
		}
	}
	return out
}
