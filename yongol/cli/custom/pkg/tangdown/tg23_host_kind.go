//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-021 — host 함수 종류 위반(yongol/model은 do만, 한 함수를 두 종류로)
package tangdown

import "fmt"

// tg23HostKind finds host references used as the wrong kind: against the
// built-in package table, and a function used as two kinds in one
// document (a rule is pure, a do has effects; a function
// is registered as exactly one kind).
func tg23HostKind(d *Document) []finding {
	seen := map[string]HostKind{}
	var out []finding
	for _, r := range d.hostRefs() {
		key := r.Package + "." + r.Name
		if p := hostKindProblem(r); p != "" {
			out = append(out, finding{At: posSpan(r.Pos), Message: p, Advice: "See GRAMMAR.md"})
		} else if k, ok := seen[key]; ok && k != r.Kind {
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("host function %s.%s is used as %s and as %s", r.Alias, r.Name, k, r.Kind), Advice: "A function is one kind: a pure rule or an effect do"})
		}
		if _, ok := seen[key]; !ok && r.Package != "" {
			seen[key] = r.Kind
		}
	}
	return out
}
