//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what collectFacts — 모든 규칙의 탐지 함수와 면제 조건을 한 번에 계산한다(사실 계산의 유일한 곳)
package manifest

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// collectFacts runs every detector of rs and computes the exemption conditions.
// It is the only place facts are computed.
func collectFacts(rs []rule, in *input, opt Options) *Facts {
	f := &Facts{Findings: make(map[RuleID][]Finding, len(rs)), Cond: conditionsOf(in), Waived: opt.Waive}
	ctx := tangine.NewContext()
	detectors := make([]func() error, len(rs))
	for i, r := range rs {
		detectors[i] = func() error {
			if found := r.Detect(in); len(found) > 0 {
				f.Findings[r.ID] = found
			}
			return nil
		}
	}
	ctx.Set("detectors", detectors)
	if err := check.InspectDetectors(ctx, nil); err != nil {
		panic(err)
	}
	return f
}
