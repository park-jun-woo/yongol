//ff:func feature=features type=rule control=iteration dimension=1
//ff:what requiredDiagnostics — op의 진단 목록에는 항목이 있어야 하며 각 항목의 필수 값을 검사한다
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

func requiredDiagnostics(src *Source, r opRef) []finding {
	p := r.Path + ".diagnostics"
	declared := r.Op.Diagnostics != nil
	if src != nil {
		_, present := src.Positions[p]
		declared = declared || present
	}
	if featureVerdict(policy.CheckingFTV008, map[string]any{
		"field":    "diagnostics",
		"declared": declared,
		"entries":  r.Op.Diagnostics,
	}) {
		return []finding{{Path: p, Message: "diagnostics requires at least one entry", Advice: "Omit diagnostics for an operation without diagnostics"}}
	}
	var out []finding
	for i, e := range r.Op.Diagnostics {
		out = append(out, e.required(fmt.Sprintf("%s[%d]", p, i))...)
	}
	return out
}
