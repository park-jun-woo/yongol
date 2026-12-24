//ff:func feature=manifest type=rule control=sequence
//ff:what judgment.rebuttal — 반박 노드 하나: 이겨 남았으면 진단, 발견이 있었는데 꺾였거나 가려졌으면 Suppression
package manifest

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// rebuttal reads one counter entry. A counter that applied and prevailed
// and was not superseded becomes diagnostics, with its basis. One that
// applied but was defeated (exception, waiver) or excluded (superseded) is
// recorded as a suppression. A counter that did not apply found nothing.
func (j *judgment) rebuttal(r rule, e tangine.TraceEntry, trace []tangine.TraceEntry) {
	ctx := tangine.NewContext()
	ctx.Set("activated", e.Activated)
	ctx.Set("excluded", e.Excluded)
	ctx.Set("verdict", e.Verdict)
	ctx.Set("actions", map[string]any{
		"emit": func() error { found, _ := e.Evidence.([]Finding); j.emit(r, found, basisOf(r, trace)); return nil },
		"suppress": func() error {
			j.suppressed = append(j.suppressed, Suppression{Rule: r.ID, By: defeatersOf(r, e, trace)})
			return nil
		},
	})
	if err := check.InspectCounter(ctx, nil); err != nil {
		j.internal(err.Error())
	}
}
