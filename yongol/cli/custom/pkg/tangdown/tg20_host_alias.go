//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-018 — host 참조에 패키지 별칭이 없다(같은 패키지 함수, 규칙 선언 없는 노드 포함)
package tangdown

import "fmt"

// tg20HostAlias finds host references without a package alias. The
// Registry key is "<path>.<Name>", so a same-package function has no key.
// A case node that is neither declared in tangdown:규칙 nor checking nor
// using is such a function too.
func tg20HostAlias(d *Document) []finding {
	var out []finding
	for _, r := range d.hostRefs() {
		if r.Alias == "" {
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("host function %q has no package alias", r.Name), Advice: "Write `별칭`.`함수` with an alias from tangdown:참조"})
		}
	}
	return append(out, d.implicitNodeFindings()...)
}
