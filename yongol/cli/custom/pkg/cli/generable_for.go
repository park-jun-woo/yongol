//ff:func feature=cli type=util control=iteration dimension=1
//ff:what generableFor — 주어진 코드 접두사(SSOT)의 check 수준 진단이 없으면 참(그 SSOT의 단독 검사를 돌려도 된다)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// generableFor reports whether diags hold no check-level diagnostic of
// the SSOT whose code prefixes are given: a package Check assumes its own
// parse succeeded, so it runs only then. A prefix matches a code's whole
// SSOT prefix (hasAnyPrefix): a cross code such as STOAV-001 is not an ST
// diagnostic.
func generableFor(diags []diagnostic.Diagnostic, prefixes ...string) bool {
	ctx := tangine.NewContext()
	items := make([]map[string]any, len(diags))
	for i, d := range diags {
		items[i] = map[string]any{"level": string(d.Level), "selected": hasAnyPrefix(d.Code, prefixes)}
	}
	ctx.Set("diagnostics", items)
	score, _ := gate.CheckingScopeblocked(ctx, nil)
	return score <= 0
}
