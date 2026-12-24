//ff:func feature=style type=rule control=sequence
//ff:what Check — 파싱된 Set을 단독 규칙(CSV-*, CSL-*) 표 전체로 검사한다(위치 순)
package style

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every single-SSOT rule on set and returns the diagnostics in
// position order. set must come from a parse without check-level
// diagnostics. Cross checks against STML and manifest are not here
// (RULES.md "교차 규칙").
func Check(set *Set) []diagnostic.Diagnostic {
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(set))
	})
}
