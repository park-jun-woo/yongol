//ff:func feature=features type=rule control=iteration dimension=1
//ff:what Check — 파싱된 features.yaml을 단독 규칙(FTV-*·FTL-*) 표 전체로 검사한다
package features

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every single-file rule on doc and returns the diagnostics in
// position order. doc must come from a parse without diagnostics. Cross
// checks against OpenAPI, DDL, SSaC and Hurl are not here.
func Check(doc *Document) []diagnostic.Diagnostic {
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		var diags []diagnostic.Diagnostic
		level, _ := diagnostic.CodeLevel(r.ID)
		for _, f := range r.Findings(doc) {
			diags = append(diags, diagnostic.Diagnostic{Pos: doc.Source.At(f.Path), Phase: diagnostic.PhaseValidate, Level: level, Code: r.ID, Message: f.Message, Advice: f.Advice})
		}
		return diags
	})
}
