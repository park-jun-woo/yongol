//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-007 — 보고 레벨(`실패를/검토를 보고하는`)은 OpenAPI 프로파일에서 금지
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// tg07Level finds nodes with an explicit report level: the rejection
// status is the code of an `error`.`Response` do, not the level.
func tg07Level(d *Document) []finding {
	if d.OpenCLI {
		return nil
	}
	var out []finding
	for _, c := range d.AST.Cases {
		for _, n := range c.Nodes {
			if n.Level != ast.LevelUnset {
				out = append(out, finding{At: stmtSpan(n.Line, n.Col, n.EndLine, n.EndCol), Message: "report level (보고하는) is not allowed in the OpenAPI profile", Advice: "Refuse in the endpoint body instead: `<사안>` 이 아니면 {code: …, message: \"…\"} 로 `error`.`Response` 한다"})
			}
		}
	}
	return out
}
