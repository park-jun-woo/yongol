//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what Document.funcFindings — 패키지 path를 부르는 host 참조가 그 Funcs 레지스트리에 없거나 종류·in/out 이름이 맞지 않으면 위반(R2)
package tangdown

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// funcFindings checks every rule and do reference of d to the package at
// path against funcs, that package's Funcs registry (R2): the function is
// registered, a known kind matches the use, and a do's argument names are
// `in:` names and its output name an `out:` name of a readable Usage.
func (d *Document) funcFindings(path string, funcs []custom.Func) []finding {
	byName := map[string]custom.Func{}
	for _, f := range funcs {
		byName[f.Name] = f
	}
	var out []finding
	for _, r := range d.hostRefs() {
		f, ok := byName[r.Name]
		switch {
		case r.Package != path:
		case judge(policy.CheckingYGV034, map[string]any{"registered": ok}):
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("%s.%s is not in the Funcs registry of %s, so TANGDOWN cannot call it", r.Alias, r.Name, path), Advice: "Register it in the package's var Funcs = tangine.Registry{…} or fix the name"})
		case judge(policy.CheckingYGV034, map[string]any{
			"kind":     string(f.Kind),
			"sameKind": string(f.Kind) == string(r.Kind),
		}):
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("%s.%s is a %s function in Funcs, used as %s", r.Alias, r.Name, f.Kind, r.Kind), Advice: "Call a rule from tangdown:규칙 and a do from a do statement"})
		}
	}
	for _, e := range d.execs() {
		if p, _ := d.seePath(funcAlias(e)); p == path {
			out = append(out, execUsageFindings(e, byName[e.Func.Name])...)
		}
	}
	return out
}
