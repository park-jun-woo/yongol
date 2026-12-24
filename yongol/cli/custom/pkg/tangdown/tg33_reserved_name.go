//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-028 — 정의 이름이 예약 맥락 루트(current-claim/request/query/client/message)다
package tangdown

import (
	"fmt"
	"slices"
)

// tg33ReservedName finds definitions named after a reserved context root:
// such a definition would shadow the root in conditions.
func tg33ReservedName(d *Document) []finding {
	reserved := []string{rootClaim, rootRequest, rootQuery, rootClient, rootMessage}
	var out []finding
	for _, def := range d.AST.Defs {
		if slices.Contains(reserved, def.Name) {
			out = append(out, finding{At: orLine(def.NameSpan, def.Line), Message: fmt.Sprintf("definition name %q is a reserved context root", def.Name), Advice: "Rename it"})
		}
	}
	return out
}
