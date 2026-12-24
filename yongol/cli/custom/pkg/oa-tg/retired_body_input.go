//ff:func feature=oatg type=rule control=selection
//ff:what retiredBodyInput — 호환용으로 남은 deprecated 선택 본문 필드만 면제한다
package oatg

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func retiredBodyInput(o operation, name string) bool {
	b := bodySchema(o.Op)
	if b == nil || len(b.AllOf) > 0 {
		return false
	}
	p := b.Properties[name]
	if p == nil || p.Value == nil {
		return false
	}
	ctx := tangine.NewContext()
	ctx.Set("deprecated", p.Value.Deprecated)
	ctx.Set("required", slices.Contains(b.Required, name))
	ctx.Set("parameter", slices.Contains(paramNames(o, true), name))
	score, _ := check.CheckingRetiredinput(ctx, nil)
	return score > 0
}
