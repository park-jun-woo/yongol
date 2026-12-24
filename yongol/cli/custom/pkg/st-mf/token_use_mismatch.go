//ff:func feature=stmf type=util control=selection
//ff:what tokenUseMismatch — 토큰이 드는 호출이 없는 app에서 토큰 쓰기와 로그인해야 보는 페이지가 짝이 안 맞으면 그 경고
package stmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tokenUseMismatch gives the STMFL-001 finding of an app without protected
// calls: auth pages without a token write, or a token write without auth
// pages.
func tokenUseMismatch(in *input, a *appSite) (finding, bool) {
	at, written := writesField(a, in.Auth.TokenField)
	ctx := tangine.NewContext()
	ctx.Set("tokenWritten", written)
	ctx.Set("hasAuthPages", len(a.SignedIn) > 0)
	ctx.Set("mode", a.Mode)
	ctx.Set("protectedCalls", len(a.Protected) > 0)
	if score, _ := policy.CheckingSTMFL001(ctx, nil); score <= 0 {
		return finding{}, false
	}
	if !written {
		return finding{
			Pos:     a.SignedIn[0],
			Message: fmt.Sprintf("app %s has pages whose access is auth, but no action writes the token to ctx[\"session\"][%q], so the generated frontend never signs in and never shows them", a.Name, in.Auth.TokenField),
			Advice:  "write the token of the sign-in action to ctx[\"session\"][<frontend.auth.token_field>] in its data-out",
		}, true
	}
	return finding{
		Pos:     at,
		Message: fmt.Sprintf("app %s saves the token, but none of its pages calls an operation that needs it or has access auth", a.Name),
		Advice:  "remove the session write, or mark the pages that need sign-in with data-access=\"auth\" and secure their operations in OpenAPI",
	}, true
}
