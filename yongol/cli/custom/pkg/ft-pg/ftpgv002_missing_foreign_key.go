//ff:func feature=ftpg type=rule control=iteration dimension=2
//ff:what FTPGV-002 — features B belongs_to A인데 B의 DDL 테이블에 A로 가는 FK(REFERENCES)가 없음(위치: belongs_to 항목)
package ftpg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/ft-pg/internal/ftpg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftpgv002MissingForeignKey finds belongs_to items A of features table B
// where no DDL table named B has a foreign key referencing A. Tables
// without a DDL table (B or A) are FTPGV-001's and are skipped.
func ftpgv002MissingForeignKey(in *input) []finding {
	var out []finding
	for _, b := range sortedKeys(in.Features.Tables) {
		for i, a := range in.Features.Tables[b].BelongsTo {
			ctx := tangine.NewContext()
			ctx.Set("childFound", len(in.Tables[b]) > 0)
			ctx.Set("parentFound", len(in.Tables[a]) > 0)
			ctx.Set("foreignKeyFound", refersTo(in.Tables[b], a))
			if score, _ := policy.CheckingFTPGV002(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: featuresPos(in.Features, fmt.Sprintf("tables.%s.belongs_to[%d]", b, i)), Message: fmt.Sprintf("features table %q belongs to %q, but DDL table %s has no foreign key referencing %s", b, a, b, a), Advice: fmt.Sprintf("Add a foreign key to %s (e.g. a column with REFERENCES %s(id)), or remove %q from belongs_to", b, a, a)})
		}
	}
	return out
}
