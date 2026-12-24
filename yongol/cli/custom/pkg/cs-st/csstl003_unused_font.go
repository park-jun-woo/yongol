//ff:func feature=csst type=rule control=iteration dimension=1
//ff:what CSSTL-003 — 앱 시트의 --font-<키> 글꼴 모음 토큰을 어느 @apply 유틸리티도, 컴포넌트 구현 글도 쓰지 않는다(sans·mono는 Tailwind 기본 글꼴이라 면제, 위치: 토큰)
package csst

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/cs-st/internal/csst"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// csstl003UnusedFont finds the font family tokens of the app's sheet that
// no @apply utility and no component implementation or shared module
// names as font-<key> (the utility, or var(--font-<key>)). --font-sans
// and --font-mono are exempt: Tailwind's preflight uses them as the
// default and the monospace family of the page. With no site read there
// is nothing to compare, so it finds nothing.
func csstl003UnusedFont(in *input) []finding {
	var out []finding
	for _, t := range in.Tokens {
		ctx := tangine.NewContext()
		ctx.Set("sites", in.Sites)
		ctx.Set("namespace", t.Namespace)
		ctx.Set("key", t.Key)
		ctx.Set("reset", t.Reset)
		ctx.Set("sub", t.Sub)
		ctx.Set("used", tokenUsed(in, "font-"+t.Key))
		if score, _ := policy.CheckingCSSTL003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: t.Pos, Message: fmt.Sprintf("font token --font-%s is used by no @apply utility and no component implementation", t.Key), Advice: fmt.Sprintf("Use font-%s in a component class or in className of a component, or remove it from @theme", t.Key)})
	}
	return out
}
