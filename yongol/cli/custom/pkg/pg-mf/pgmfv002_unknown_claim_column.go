//ff:func feature=pgmf type=rule control=iteration dimension=1
//ff:what PGMFV-002 — 클레임 키가 user_table의 열이 아님(위치: 그 클레임 필드)
package pgmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/pg-mf/internal/pgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// pgmfv002UnknownClaimColumn finds claims of backend.auth.claims whose key
// is a column of no definition of the user_table. Nothing is judged when
// the user_table is no table (PGMFV-001).
func pgmfv002UnknownClaimColumn(in *input) []finding {

	var out []finding
	for _, field := range sortedKeys(in.Auth.Claims) {
		c := in.Auth.Claims[field]
		ctx := tangine.NewContext()
		ctx.Set("claimKey", c.Key)
		ctx.Set("columnFound", hasColumn(in.UserTables, c.Key))
		ctx.Set("userTables", len(in.UserTables))
		ctx.Set("sessionIDColumn", hasColumn(in.Tables["user_sessions"], "id"))
		if score, _ := policy.CheckingPGMFV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: in.Source.At("backend.auth.claims." + field), Message: fmt.Sprintf("claim %s key %q is no column of user_table %s", field, c.Key, in.UserTables[0].Name), Advice: "Write the key as the user_table column the claim comes from, or add that column to the table"})
	}
	return out
}
