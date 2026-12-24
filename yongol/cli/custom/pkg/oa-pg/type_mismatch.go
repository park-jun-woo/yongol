//ff:func feature=oapg type=rule control=sequence
//ff:what typeMismatch — 열 매핑과 속성의 타입·형식을 OAPGV-001에 전달한다
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func typeMismatch(s *openapi3.Schema, want oaType, mapped bool) bool {
	ctx := tangine.NewContext()
	ctx.Set("mapped", mapped)
	ctx.Set("expected", want.Type)
	ctx.Set("actual", propType(s))
	ctx.Set("requiredFormat", want.Format)
	ctx.Set("format", s.Format)
	ctx.Set("text", want.Text)
	score, _ := policy.CheckingOAPGV001(ctx, nil)
	return score > 0
}
