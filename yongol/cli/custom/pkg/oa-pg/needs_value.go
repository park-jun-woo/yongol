//ff:func feature=oapg type=rule control=sequence
//ff:what needsValue — 열 제약과 요청 속성 선언을 OAPGV-002에 전달한다
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/oa-pg/internal/oapg"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func needsValue(c schema.Column, p *openapi3.SchemaRef, required bool) bool {
	ctx := tangine.NewContext()
	ctx.Set("notNull", c.NotNull)
	ctx.Set("hasDefault", c.HasDefault)
	ctx.Set("identity", c.Identity != "")
	ctx.Set("rawType", c.RawType)
	ctx.Set("readOnly", p.Value.ReadOnly)
	ctx.Set("required", required)
	ctx.Set("inlineProperty", p.Ref == "")
	score, _ := policy.CheckingOAPGV002(ctx, nil)
	return score > 0
}
