//ff:func feature=stmf type=rule control=iteration dimension=1
//ff:what STMFV-004 — 프런트엔드가 켜졌는데 app의 frontend/에 STML 페이지가 하나도 없음(위치: frontend 폴더)
package stmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// stmfv004NoPage finds the apps whose site has no page while the frontend
// is on (an app only has a site then): the generator would build a
// frontend with no screen at all.
func stmfv004NoPage(in *input) []finding {
	var out []finding
	for _, a := range in.Apps {
		ctx := tangine.NewContext()
		ctx.Set("pages", len(a.Site.Pages))
		if score, _ := policy.CheckingSTMFV004(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     diagnostic.Pos{File: a.Site.Dir},
			Message: fmt.Sprintf("the frontend is on, but app %s has no STML page in %s", a.Name, a.Site.Dir),
			Advice:  "write the app's pages (*.html with data-route) in its frontend folder, or turn the frontend off (frontend.enabled: false in manifest.yaml)",
		})
	}
	return out
}
