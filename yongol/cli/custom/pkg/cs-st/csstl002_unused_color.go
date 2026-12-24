//ff:func feature=csst type=rule control=iteration dimension=1
//ff:what CSSTL-002 — 앱 시트의 --color-<키> 토큰을 어느 @apply 유틸리티도, 컴포넌트 구현 글도 쓰지 않는다(위치: 토큰)
package csst

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/cs-st/internal/csst"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// csstl002UnusedColor finds the color tokens of the app's sheet that no
// @apply utility and no component implementation or shared module names:
// a color utility or variable ends in -<key> (bg-<key>, text-<key>/50,
// var(--color-<key>)). Resets and sub-properties are not colors of their
// own. With no site read there is nothing to compare, so it finds
// nothing.
func csstl002UnusedColor(in *input) []finding {
	var out []finding
	for _, t := range in.Tokens {
		ctx := tangine.NewContext()
		ctx.Set("sites", in.Sites)
		ctx.Set("namespace", t.Namespace)
		ctx.Set("key", t.Key)
		ctx.Set("reset", t.Reset)
		ctx.Set("sub", t.Sub)
		ctx.Set("used", tokenUsed(in, "-"+t.Key))
		if score, _ := policy.CheckingCSSTL002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: t.Pos, Message: fmt.Sprintf("color token --color-%s is used by no @apply utility and no component implementation", t.Key), Advice: fmt.Sprintf("Use it in a component class (e.g. bg-%s, text-%s) or in className of a component, or remove it from @theme", t.Key, t.Key)})
	}
	return out
}
