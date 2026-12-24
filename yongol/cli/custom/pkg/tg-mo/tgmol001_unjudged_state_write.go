//ff:func feature=tgmo type=rule control=iteration dimension=3
//ff:what TGMOL-001 — 흐름 문서의 model do가 UPDATE로 자원 테이블 상태 열을 SET하는데 그 문서가 그 테이블 전이 사안을 하나도 판정하지 않음(위치: 함수)
package tgmo

import (
	"fmt"
	"maps"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmol001UnjudgedStateWrite finds yongol/model dos whose UPDATE query
// sets the state column of a resource table (the column its transitions
// test) while the document judges no transition case of that table, not
// even through a case of its folder or of the resource documents. undo
// statements (compensation), tables whose transitions name no column and
// queries columnWrites cannot read are not judged.
func tgmol001UnjudgedStateWrite(in *input) []finding {
	tables := slices.Sorted(maps.Keys(in.StateColumns))
	var out []finding
	for _, d := range in.Docs {
		for _, c := range d.Calls {
			if c.Query == nil {
				continue
			}
			for _, t := range tables {
				col := in.StateColumns[t]
				writes, guarded := columnWrites(c.Query, t, col, in.Transitions)
				ctx := tangine.NewContext()
				ctx.Set("writes", writes)
				ctx.Set("guarded", guarded)
				ctx.Set("column", col)
				ctx.Set("judged", d.Judged[t])
				ctx.Set("doCall", c.Exec.Kind == ast.DoExec)
				if score, _ := policy.CheckingTGMOL001(ctx, nil); score <= 0 {
					continue
				}
				out = append(out, finding{Pos: funcPos(d.Path, c.Exec), Message: fmt.Sprintf("%s sets state column %s of %s, but the document judges no transition case of %s", funcName(c.Exec), col, t, t), Advice: "Judge the transition this write makes (`별칭`.`A → B` 이 아니면 … or a checking node on it) before the do, or leave the state column out of the UPDATE"})
			}
		}
	}
	return out
}
