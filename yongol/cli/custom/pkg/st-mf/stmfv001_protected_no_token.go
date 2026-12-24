//ff:func feature=stmf type=rule control=iteration dimension=1
//ff:what STMFV-001 — bearer·hybrid app의 화면이 토큰이 드는 op를 부르는데 어느 action도 ctx["session"][token_field]에 토큰을 쓰지 않는다
package stmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stmfv001ProtectedNoToken reports, once per app whose effective auth mode
// is bearer or hybrid, the first call to an operation that needs a token
// when no action of the app writes a session field other than
// refresh_field: the generated client sends the access token only after
// an action saved it, so every such call is refused. A write of a field
// that is neither token_field nor refresh_field is STMFV-003's.
func stmfv001ProtectedNoToken(in *input) []finding {
	var out []finding
	for _, a := range in.Apps {
		ctx := tangine.NewContext()
		ctx.Set("mode", a.Mode)
		ctx.Set("protectedCalls", len(a.Protected))
		fields := writtenFields(a)
		ctx.Set("fieldCount", len(fields))
		ctx.Set("fields", fields)
		ctx.Set("refresh", in.Auth.RefreshField)
		if score, _ := policy.CheckingSTMFV001(ctx, nil); score <= 0 {
			continue
		}
		c := a.Protected[0]
		out = append(out, finding{
			Pos:     c.Pos,
			Message: fmt.Sprintf("app %s (auth mode %s) calls %s, which needs a token, but no action writes the token to ctx[\"session\"][%q]", a.Name, a.Mode, c.Op, in.Auth.TokenField),
			Advice:  "write the token of the sign-in action to ctx[\"session\"][<frontend.auth.token_field>] in its data-out, declaring frontend.auth.token_field when absent",
		})
	}
	return out
}
