//ff:func feature=tgpg type=rule control=iteration dimension=1
//ff:what TGPGV-003 — 자원 문서가 DDL 테이블 행 키 아래 그 테이블에 없는 열을 읽음(위치: 경로 줄)
package tgpg

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/tg-pg/internal/tgpg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgpgv003UnknownRowColumn finds context paths of resource documents
// whose root is the row key of a DDL table (its kebab-case name) and
// whose second step is the kebab name of no column of that table.
func tgpgv003UnknownRowColumn(in *input) []finding {
	var out []finding
	for _, r := range in.Refs {
		if len(r.Steps) == 0 {
			continue
		}
		defs := in.Tables[strings.ReplaceAll(r.Steps[0], "-", "_")]
		var col string
		if len(r.Steps) > 1 {
			col = r.Steps[1]
		}
		ctx := tangine.NewContext()
		ctx.Set("steps", len(r.Steps))
		ctx.Set("tableFound", len(defs) > 0)
		ctx.Set("column", col)
		ctx.Set("columns", columnNames(defs))
		if score, _ := policy.CheckingTGPGV003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: r.Pos, Message: fmt.Sprintf("context path 맥락[%q][%q] reads column %s of table %s, which has no such column", r.Steps[0], r.Steps[1], r.Steps[1], defs[0].Name), Advice: "Write the kebab-case name of a column of the table, or add the column to its DDL"})
	}
	return out
}
