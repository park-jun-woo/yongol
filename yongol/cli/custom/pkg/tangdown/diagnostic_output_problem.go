//ff:func feature=tangdown type=rule control=selection
//ff:what diagnosticOutputProblem — 출력 코드와 판정 이름·실제 호출 여부를 대조한다
package tangdown

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func diagnosticOutputProblem(e ast.Exec, known map[string]string, judged map[string]int, begins int) string {
	c, _ := execArg(e, "code")
	r, _ := execArg(e, "result")
	check := policy.CheckingYGV033
	switch {
	case judge(check, map[string]any{"site": "sequence", "begins": begins}):
		return "diagnostic.FromJudgment requires a preceding diagnostic.Begin"
	case judge(check, map[string]any{"site": "code", "codeKind": string(c.Kind)}):
		return "diagnostic.FromJudgment needs a literal code for static verification"
	case judge(check, map[string]any{"site": "severity", "declaredSeverity": known[c.Value]}):
		if known[c.Value] == "" {
			return fmt.Sprintf("undeclared diagnostic %q for this operation", c.Value)
		}
		return fmt.Sprintf("guidance %q cannot be emitted as a diagnostic", c.Value)
	case judge(check, map[string]any{
		"site": "result", "resultKind": string(r.Kind), "resultRoot": r.Value,
		"resultKey": r.Sub, "code": c.Value, "field": r.Field,
	}):
		return fmt.Sprintf("diagnostic %q requires result judgments[%q]", c.Value, c.Value)
	case judge(check, map[string]any{"site": "judgment", "priorJudgments": judged[c.Value]}):
		return fmt.Sprintf("diagnostic %q has no reachable case judged before this output", c.Value)
	}
	return ""
}
