//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-008 — 구조체 정의·파일 정의·타입 붙은 상수는 프로파일에서 금지
package tangdown

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// tg08Definition finds definitions the profile does not take: struct
// types and typed constants (types come from DDL, OpenAPI, Models and the
// Registry) and file-backed lists (no file reads at run time).
func tg08Definition(d *Document) []finding {
	var out []finding
	for _, def := range d.AST.Defs {
		kind := ""
		if def.Kind == ast.StructDef {
			kind = "struct definition"
		} else if def.Kind == ast.FileSpecDef {
			kind = "file-backed definition"
		} else if def.SpecRef != nil {
			kind = "typed constant"
		}
		if kind != "" {
			out = append(out, finding{At: stmtSpan(def.Line, def.Col, def.EndLine, def.EndCol), Message: fmt.Sprintf("%s %q is not allowed in the yongol profile", kind, def.Name), Advice: "Use a plain constant or a string list"})
		}
	}
	return out
}
