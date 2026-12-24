//ff:func feature=csst type=rule control=iteration dimension=1
//ff:what CSSTL-001 — 앱의 style.css 컴포넌트 클래스를 그 앱의 어느 페이지·레이아웃 class도, 컴포넌트 구현(.tsx·공유 모듈) 글도 쓰지 않는다(위치: style.css 선택자)
package csst

import (
	"fmt"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/cs-st/internal/csst"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// csstl001UnusedComponent finds component classes of the app's sheet that
// no class="…" of any page or layout uses and no component implementation
// or shared module names as a word. With no site read there is nothing to
// compare, so it finds nothing.
func csstl001UnusedComponent(in *input) []finding {
	used := map[string]bool{}
	for _, u := range in.Uses {
		used[u.Name] = true
	}
	var out []finding
	for _, c := range in.Components {
		ctx := tangine.NewContext()
		ctx.Set("sites", in.Sites)
		ctx.Set("referenced", used[c.Name])
		ctx.Set("mentioned", slices.ContainsFunc(in.Sources, func(src string) bool { return wordIn(src, c.Name) }))
		if score, _ := policy.CheckingCSSTL001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: c.Pos, Message: fmt.Sprintf("component class .%s is used by no STML page or layout and named by no component implementation", c.Name), Advice: "Use it in class=\"…\" of a page or layout or in className of a component (components/<name>.tsx or a shared _<name>.tsx), or remove it from @layer components"})
	}
	return out
}
