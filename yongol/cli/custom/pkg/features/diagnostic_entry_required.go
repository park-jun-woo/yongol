//ff:func feature=features type=rule control=selection
//ff:what DiagnosticEntry.required — 번호·요약·심각도와 실행 진단의 메시지 템플릿을 확인한다
package features

import (
	"strings"
	"text/template"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

func (e DiagnosticEntry) required(p string) []finding {
	out := requiredValues(p, "diagnostic", [2]string{"code", strings.TrimSpace(e.Code)}, [2]string{"summary", strings.TrimSpace(e.Summary)})
	if featureVerdict(policy.CheckingFTV008, map[string]any{"field": "severity", "value": e.Severity}) {
		out = append(out, finding{Path: p + ".severity", Message: "diagnostic severity must be ERROR, WARNING or guidance", Advice: "Choose ERROR or WARNING for checks, guidance for documentation only"})
	}
	_, err := template.New(e.Code).Option("missingkey=error").Parse(e.Message)
	if featureVerdict(policy.CheckingFTV008, map[string]any{
		"field":          "message",
		"severity":       e.Severity,
		"message":        strings.TrimSpace(e.Message),
		"templateParsed": err == nil,
	}) {
		if err != nil {
			out = append(out, finding{Path: p + ".message", Message: "invalid diagnostic message template: " + err.Error(), Advice: "Use a valid Go text/template message"})
			return out
		}
		return append(out, finding{Path: p + ".message", Message: "diagnostic message is required", Advice: "Write a non-empty message for this diagnostic"})
	}
	return out
}
