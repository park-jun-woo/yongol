//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what roleFindings — data-roles 값 목록 중 manifest 역할 어휘에 없는 것마다 진단 하나
package stmf

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// roleFindings reports every role of roles (the data-roles of what) that
// the manifest does not know, at at.
func roleFindings(in *input, what string, roles []string, at diagnostic.Pos) []finding {
	var out []finding
	for _, r := range roles {
		ctx := tangine.NewContext()
		ctx.Set("role", r)
		ctx.Set("roles", sortedKeys(in.Roles))
		if score, _ := policy.CheckingSTMFV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     at,
			Message: fmt.Sprintf("data-roles of %s names role %q, which manifest.yaml does not declare (roles: %s)", what, r, strings.Join(sortedKeys(in.Roles), ", ")),
			Advice:  "write a role declared under the manifest root roles (or guest, signed, admin), or declare the role there",
		})
	}
	return out
}
