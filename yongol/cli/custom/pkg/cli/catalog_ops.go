//ff:func feature=cli type=util control=iteration dimension=2
//ff:what catalogOps — 생성기가 request.catalog를 주입하는 업무만 모은다
package cli

import "github.com/park-jun-woo/yongol/pkg/yongol"

func catalogOps(app *yongol.App) map[string]bool {
	out := map[string]bool{}
	if app.Features == nil {
		return out
	}
	for _, f := range app.Features.Features {
		for _, op := range f.Ops {
			out[op.OperationID] = len(op.Diagnostics) > 0
		}
	}
	return out
}
