//ff:func feature=stoa type=util control=sequence
//ff:what typeContext — JSON 형과 URL 변환의 관측값
package stoa

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func typeContext(ctx tangine.Context, have, want *vtype, kind string, param bool) {
	ctx.Set("sourceKnown", have != nil)
	ctx.Set("targetKnown", want != nil)
	ctx.Set("sourceKind", kind)
	ctx.Set("parameter", param)
	ctx.Set("urlText", have != nil && have.URL)
	if want == nil {
		return
	}
	ctx.Set("targetKinds", want.Kinds)
	ctx.Set("nullable", want.Nullable)
}
