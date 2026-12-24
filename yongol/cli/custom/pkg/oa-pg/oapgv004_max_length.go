//ff:func feature=oapg type=rule control=iteration dimension=1
//ff:what OAPGV-004 — 요청 본문 $ref 스키마에서 길이를 정한 글자 열(VARCHAR(n)·CHAR(n))의 string 속성에 maxLength가 없거나 n보다 크면 진단한다(구 XDO-67·XDO-70)
package oapg

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// oapgv004MaxLength reports every string property of a request body
// schema (requestColumnProps) whose column is a character type of
// declared length n (VARCHAR(n), CHAR(n); not an array) and that declares
// no maxLength or one above n: the API accepts text the column cannot
// hold. A maxLength below n is the API's own, stricter limit.
func oapgv004MaxLength(in *input) []finding {
	var out []finding
	for _, cp := range requestColumnProps(in) {
		n := cp.Column.Type.Length
		var limit uint64
		if cp.S.MaxLength != nil {
			limit = *cp.S.MaxLength
		}
		ctx := tangine.NewContext()
		ctx.Set("columnKind", string(cp.Column.Type.Kind))
		ctx.Set("length", n)
		ctx.Set("arrayDims", cp.Column.Type.ArrayDims)
		ctx.Set("propertyType", propType(cp.S))
		ctx.Set("maxLength", float64(limit))
		ctx.Set("specified", cp.S.MaxLength != nil)
		if score, _ := policy.CheckingOAPGV004(ctx, nil); score <= 0 {
			continue
		}
		got := "no maxLength"
		if cp.S.MaxLength != nil {
			got = "maxLength " + strconv.FormatUint(*cp.S.MaxLength, 10)
		}
		out = append(out, finding{
			Pos:     propPos(cp.Doc, cp.S),
			Message: "schema " + cp.Schema + " property " + cp.Prop + " has " + got + ", but column " + cp.Table.Name + "." + cp.Column.Name + " (" + cp.Column.RawType + ") holds at most " + strconv.Itoa(n) + " characters",
			Advice:  "give the property maxLength: " + strconv.Itoa(n) + " (or less), or widen the column",
		})
	}
	return out
}
