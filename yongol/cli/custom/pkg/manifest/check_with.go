//ff:func feature=manifest type=rule control=sequence
//ff:what checkWith — 주어진 규칙 표로 검사한다: 사실 계산 → 단순 규칙 진단 + 그래프 판정 진단
package manifest

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkWith checks doc against rule table rs (Check passes the real table;
// tests pass small ones).
func checkWith(rs []rule, doc *Document, opt Options) Report {
	in := &input{m: doc.Manifest, e: Resolve(doc.Manifest), dir: opt.Dir}
	if doc.Source != nil {
		in.keys = doc.Source.Positions
		in.controllerWritten = in.written("backend.controller")
	}
	var facts *Facts
	j := newJudgment(rs, doc.Source)
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	actions["measure"] = func() error { facts = collectFacts(rs, in, opt); return nil }
	actions["simple"] = func() error { j.simple(facts); return nil }
	actions["judge"] = func() error { j.judge(rs, facts); return nil }
	actions["sort"] = func() error { diagnostic.Sort(j.diags); return nil }
	if err := check.InspectManifest(ctx, nil); err != nil {
		j.internal(err.Error())
	}
	return Report{Diagnostics: j.diags, Invariants: j.invariants, Suppressed: j.suppressed, Generable: diagnostic.Generable(j.diags)}
}
