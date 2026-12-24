//ff:func feature=tgmf type=rule control=iteration dimension=2
//ff:what TGMFV-002 — policy.IsInRole 규칙의 role 글자가 루트 roles·예약 역할에 없음(위치: 그 값)
package tgmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mf/internal/tgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmfv002UnknownRole finds rules using IsInRole of tangstd/policy whose
// role argument is a string literal that is neither a root role nor a
// reserved role: no token carries it, so the rule never holds. A role
// read from the context is not judged.
func tgmfv002UnknownRole(in *input) []finding {
	roles := sortedKeys(in.Roles)
	var out []finding
	for _, d := range in.Docs {
		aliases := seeAliases(d.AST, "tangstd/policy")
		for _, r := range d.AST.Rules {
			a, ok := roleLiteral(r, aliases)
			ctx := tangine.NewContext()
			ctx.Set("role", a.Value)
			ctx.Set("roles", roles)
			ctx.Set("literal", ok)
			if score, _ := policy.CheckingTGMFV002(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(d.Path, a.ValueSpan, r.Line, r.Col), Message: fmt.Sprintf("rule %q checks role %q, which is not in roles or a reserved role (guest, signed, admin)", r.Name, a.Value), Advice: "Name a role of the manifest roles, or declare the role there (id, desc)"})
		}
	}
	return out
}
