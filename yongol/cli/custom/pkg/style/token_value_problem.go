//ff:func feature=style type=rule control=selection
//ff:what tokenValueProblem — 토큰 값 하나의 문제(초기화는 initial, var()·theme() 금지, 네임스페이스의 값 꼴), 없으면 ""
package style

import (
	"strconv"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// tokenValueProblem returns what is wrong with the value of t, or "".
func tokenValueProblem(t Token) string {
	lower := strings.ToLower(t.Value)
	kind := valueKind(t)
	reference := strings.Contains(lower, "var(") || strings.Contains(lower, "theme(")
	if !judge(policy.CheckingCSV003, map[string]any{
		"namespace": t.Namespace,
		"reset":     t.Reset,
		"value":     lower,
		"reference": reference,
		"fits":      valueFits(kind, lower),
	}) {
		return ""
	}
	switch {
	case t.Reset:
		return "namespace reset " + t.Name + " takes initial, not " + strconv.Quote(t.Value)
	case reference:
		return t.Name + " refers to another variable; token values are literal in the subset"
	default:
		return "value " + strconv.Quote(t.Value) + " of " + t.Name + " is not a " + kind
	}
}
