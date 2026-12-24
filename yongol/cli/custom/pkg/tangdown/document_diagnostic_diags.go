//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-033 — op의 진단 선언과 TANGDOWN 업무가 실제로 판정하고 출력하는 코드의 양방향 대조
package tangdown

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Only the actual host package participates, regardless of its alias.
// Conditions are followed in source order. Merely defining a case, or
// judging it only after its output, does not supply a judgment.
func (d *Document) diagnosticDiags(f *features.Document, e catalogEntry, index map[string]caseAt) []diagnostic.Diagnostic {
	if e.Op == nil {
		return nil
	}
	entries := e.Op.Diagnostics
	known := map[string]string{}
	for _, v := range entries {
		known[v.Code] = v.Severity
	}
	seen, judged, used := map[string]bool{}, map[string]int{}, map[string]int{}
	var out []diagnostic.Diagnostic
	begins := 0
	for _, x := range d.execs() {
		if k, ok := d.caseRefKey(x.NodeAlias, x.Node); ok && len(entries) > 0 {
			walkCases(index, []string{k}, seen, func(at caseAt) { judged[at.Case.Name]++ })
		}
		if !d.isHost(x, "tangstd/diagnostic", "") || (x.Func.Name != "Begin" && x.Func.Name != "FromJudgment") {
			continue
		}
		if judge(policy.CheckingYGV033, map[string]any{"site": "catalog", "entries": len(entries)}) {
			return []diagnostic.Diagnostic{validateDiag(d.pos(x.Line), CodeOpDocument, fmt.Sprintf("op %q uses diagnostics but has no diagnostics in features", e.Name), "Declare the diagnostics on this operation")}
		}
		problem := ""
		switch x.Func.Name {
		case "Begin":
			begins++
			problem = diagnosticBeginProblem(x)
		case "FromJudgment":
			code, _ := execArg(x, "code")
			used[code.Value]++
			problem = diagnosticOutputProblem(x, known, judged, begins)
		}
		if problem != "" {
			out = append(out, d.crossDiag(CodeOpDocument, stmtSpan(x.Line, x.Col, x.EndLine, x.EndCol), problem, "Match diagnostic.Begin and diagnostic.FromJudgment to this operation's executable diagnostics"))
		}
	}
	for i, v := range entries {
		if !judge(policy.CheckingYGV033, map[string]any{"site": "declaration", "severity": v.Severity, "emissions": used[v.Code]}) {
			continue
		}
		key := fmt.Sprintf("%s.diagnostics[%d].code", strings.TrimSuffix(e.Key, ".op"), i)
		out = append(out, validateDiag(featuresPos(f, key), CodeOpDocument, fmt.Sprintf("op %q declares diagnostic %q but never emits it", e.Name, v.Code), "Judge the case and emit its result with diagnostic.FromJudgment"))
	}
	return out
}
