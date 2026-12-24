//ff:func feature=csst type=rule control=sequence
//ff:what Check — 앱의 style.css와 앱 이름별 STML 사이트를 대조해 CSST 진단을 위치 순으로 낸다
package csst

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Style ↔ STML cross rule on the style set and the STML
// site of the app (keyed by app name). It is called once per app: the
// component vocabulary is the app's sheet. A nil set or a set without the
// app's sheet gives no diagnostics; a nil site is skipped. Diagnostics
// are validate-phase, sorted by position; the level follows the code.
func Check(set *style.Set, sites map[string]*stml.Site) []diagnostic.Diagnostic {
	if set == nil || set.Shared == nil {
		return nil
	}
	in := newInput(set.Shared, sites)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Findings(in))
	})
}
