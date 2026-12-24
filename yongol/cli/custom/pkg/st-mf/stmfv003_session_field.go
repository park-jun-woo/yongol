//ff:func feature=stmf type=rule control=iteration dimension=2
//ff:what STMFV-003 — action이 쓰는 ctx["session"] 필드가 frontend.auth의 token_field도 refresh_field도 아니다(생성기가 멈춤)
package stmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/st-mf/internal/stmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stmfv003SessionField reports every ctx["session"] write whose field is
// neither frontend.auth.token_field nor refresh_field (an undeclared one
// matches nothing): the generated session keeps only the access and the
// refresh token, so the frontend generator stops on any other field.
func stmfv003SessionField(in *input) []finding {
	var declared []string
	for _, name := range []string{in.Auth.TokenField, in.Auth.RefreshField} {
		if name != "" {
			declared = append(declared, name)
		}
	}
	var out []finding
	for _, a := range in.Apps {
		for _, w := range a.Writes {
			ctx := tangine.NewContext()
			ctx.Set("declaredFields", declared)
			ctx.Set("sessionField", w.Field)

			if score, _ := policy.CheckingSTMFV003(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{
				Pos:     w.Pos,
				Message: fmt.Sprintf("ctx[\"session\"][%q] is neither frontend.auth.token_field (%q) nor refresh_field (%q)", w.Field, in.Auth.TokenField, in.Auth.RefreshField),
				Advice:  "write the token to ctx[\"session\"][<token_field>] and the refresh token to ctx[\"session\"][<refresh_field>], declaring them under frontend.auth; put other results in another ctx key",
			})
		}
	}
	return out
}
