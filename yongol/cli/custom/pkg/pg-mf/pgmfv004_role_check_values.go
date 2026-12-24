//ff:func feature=pgmf type=rule control=iteration dimension=2
//ff:what PGMFV-004 — 루트 roles의 역할이 역할 클레임(Role·Roles) 열의 CHECK (col IN (...)) 값에 없음(위치: 그 역할 id)
package pgmf

import (
	"fmt"
	"strconv"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/pg-mf/internal/pgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// roleClaimFields are the claim fields that carry the user's role (Role,
// one role) or roles (Roles, several): GRAMMAR.md backend.auth.claims.
var roleClaimFields = []string{"Role", "Roles"}

// pgmfv004RoleCheckValues finds root roles that the enum CHECK
// (column IN (...)) of a role claim's user_table column does not allow: no
// user can be stored with that role. A role claim column without an enum
// CHECK, or missing (PGMFV-002), is not judged; the reserved roles are not
// stored roles and are judged only when declared at the root.
func pgmfv004RoleCheckValues(in *input) []finding {
	var out []finding
	for _, field := range roleClaimFields {
		c, ok := in.Auth.Claims[field]
		allowed, judged := checkValues(in.UserTables, c.Key)

		for i, r := range in.Roles {
			ctx := tangine.NewContext()
			ctx.Set("allowed", allowed[r.ID])
			ctx.Set("roleClaim", ok)
			ctx.Set("checkFound", judged)
			if score, _ := policy.CheckingPGMFV004(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: in.Source.At("roles[" + strconv.Itoa(i) + "].id"), Message: fmt.Sprintf("role %q is not allowed by the CHECK of column %s (claim %s) of user_table %s, which allows %s", r.ID, c.Key, field, in.UserTables[0].Name, strings.Join(sortedKeys(allowed), ", ")), Advice: fmt.Sprintf("Add '%s' to the CHECK (%s IN (...)) of the column, or drop the role from roles", r.ID, c.Key)})
		}
	}
	return out
}
