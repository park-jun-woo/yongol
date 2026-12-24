//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what compatible — 배열 항목까지 각 형을 해당 사안에서 평가
package stoa

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func compatible(have, want *vtype, param bool, u use, o *operation) bool {
	for _, kind := range typeKinds(have) {
		var ctx tangine.Context = tangine.NewContext()
		judge := policy.CheckingSTOAV019
		if o != nil {
			ctx = callContext(u, *o, true)
			judge = policy.CheckingSTOAV018
		} else if want != nil {
			ctx.Set("numberAllowed", slices.Contains(want.Kinds, "number"))
		}
		typeContext(ctx, have, want, kind, param)
		if score, _ := judge(ctx, nil); score > 0 {
			return false
		}
	}
	if have == nil || want == nil || have.Item == nil || want.Item == nil {
		return true
	}
	return compatible(have.Item, want.Item, false, u, o)
}
