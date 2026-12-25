//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what withCodeMeta — 규칙 표(코드·탐지 함수)에 코드표의 설명과 TANGDOWN의 면제·우선순위를 채우고 그래프 경로를 유도한다
package manifest

import (
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Resolve edges once at table construction. codes.yaml describes the edges
// for readers, but the graph takes its relations from ManifestRelations.
func withCodeMeta(rows []rule) []rule {
	infos := map[string]diagnostic.CodeInfo{}
	for _, c := range CodeInfos() {
		infos[c.Code] = c
	}
	shadowed := map[RuleID]bool{}
	for i := range rows {
		c := infos[string(rows[i].ID)]
		rows[i].Invariant, rows[i].Why = Invariant(c.Invariant), c.Why
		for _, x := range []Cond{XOpenCLI, XNoCookie, XCookie, XProxy, XMFAOff, XCORSOff, XTraceOff, XFrontOff, XTongmun} {
			if manifestCase(policy.CheckingManifestExemption, map[string]any{"edge": string(x) + ">" + string(rows[i].ID)}) {
				rows[i].Except = append(rows[i].Except, x)
			}
		}
		if !manifestCase(policy.CheckingManifestPrioritySource, map[string]any{"source": string(rows[i].ID)}) {
			continue
		}
		for _, target := range rows {
			if manifestCase(policy.CheckingManifestPriority, map[string]any{"edge": string(rows[i].ID) + ">" + string(target.ID)}) {
				rows[i].Supersedes = append(rows[i].Supersedes, target.ID)
				shadowed[target.ID] = true
			}
		}
	}
	for i := range rows {
		r := &rows[i]
		ctx := tangine.NewContext()
		ctx.Set("exceptions", len(r.Except))
		ctx.Set("supersedes", len(r.Supersedes))
		ctx.Set("lintRule", r.level() == diagnostic.LevelLint)
		ctx.Set("shadowed", shadowed[r.ID])
		score, _ := check.CheckingGraphrequired(ctx, nil)
		r.Graph = score > 0
	}
	return rows
}
