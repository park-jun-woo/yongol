//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-009 — `필수다, 타입 T`의 타입은 프로파일에서 금지
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tg09RequireType finds required fields written with a type: field types
// come from the SSOT the root names (GRAMMAR.md).
func tg09RequireType(d *Document) []finding {
	var all []ast.Require
	for _, c := range d.AST.Cases {
		all = append(all, c.Requires...)
	}
	for _, ep := range d.AST.Provides {
		all = append(all, ep.Requires...)
	}
	var out []finding
	for _, q := range all {
		if q.Type != "" {
			out = append(out, finding{At: stmtSpan(q.Line, q.Col, q.EndLine, q.EndCol), Message: fmt.Sprintf("required field %q has a type; the profile takes types from the SSOTs", q.Field), Advice: "Drop `타입 …`"})
		}
	}
	return out
}
