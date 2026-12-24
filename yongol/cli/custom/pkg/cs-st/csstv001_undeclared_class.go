//ff:func feature=csst type=rule control=iteration dimension=1
//ff:what CSSTV-001 — STML class 이름이 앱의 style.css @layer components에 없다(위치: STML의 class 이름)
package csst

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/cs-st/internal/csst"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// csstv001UndeclaredClass finds class names of pages and layouts that are
// not a component class of the app's sheet. The STML class is where it
// is reported: the page names the class.
func csstv001UndeclaredClass(in *input) []finding {
	names := make([]string, 0, len(in.Components))
	for _, c := range in.Components {
		names = append(names, c.Name)
	}
	components := tangine.NewStringListSpec("components", names)
	var out []finding
	for _, u := range in.Uses {
		ctx := tangine.NewContext()
		ctx.Set("class", u.Name)
		ctx.Set("components", components)
		if score, _ := policy.CheckingCSSTV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: u.Pos, Message: fmt.Sprintf("class %q is not a component class of the app's style.css", u.Name), Advice: "Declare ." + u.Name + " { @apply …; } in @layer components of style.css, or use a component class it declares"})
	}
	return out
}
