//ff:func feature=stmf type=rule control=iteration dimension=1
//ff:what STMFL-002 — frontend.auth.refresh_field를 적었는데 토큰을 쓰는 app의 어느 action도 ctx["session"][refresh_field]를 쓰지 않는다
package stmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stmfl002RefreshNotWritten warns, when frontend.auth.refresh_field is
// declared, for every app that writes the token but never the refresh
// token: the generated session has no refresh token to renew with, so the
// user is signed out when the access token expires.
func stmfl002RefreshNotWritten(in *input) []finding {

	var out []finding
	for _, a := range in.Apps {
		at, ok := writesField(a, in.Auth.TokenField)
		_, refresh := writesField(a, in.Auth.RefreshField)
		ctx := tangine.NewContext()
		ctx.Set("refreshField", in.Auth.RefreshField)
		ctx.Set("tokenWritten", ok)
		ctx.Set("refreshWritten", refresh)
		if score, _ := policy.CheckingSTMFL002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{
			Pos:     at,
			Message: fmt.Sprintf("frontend.auth.refresh_field is %q, but app %s saves the token without writing ctx[\"session\"][%q], so its session ends when the token expires", in.Auth.RefreshField, a.Name, in.Auth.RefreshField),
			Advice:  "also write the refresh token of the sign-in action to ctx[\"session\"][<refresh_field>], or remove refresh_field and refresh_op",
		})
	}
	return out
}
