//ff:func feature=tgmf type=util control=iteration dimension=2
//ff:what tokenClaimFindings — 문서 하나에서 토큰 발급 claims 객체의 선언 안 된 키들
package tgmf

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	policy "github.com/park-jun-woo/yongol/pkg/tg-mf/internal/tgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tokenClaimFindings returns a finding per key of a claims object literal
// (tokenClaims) of d that is not in keys, at the key. The dos of yongol/mfa
// count with two-factor login on (twoFactor).
func tokenClaimFindings(d *tangdown.Document, keys []string, enabled, twoFactor bool) []finding {
	auth := seeAliases(d.AST, "tangstd/auth")
	var mfa map[string]bool
	if twoFactor {
		mfa = seeAliases(d.AST, tangdown.PathMFA)
	}
	var out []finding
	for _, e := range docExecs(d.AST) {
		for _, it := range append(tokenClaims(e, auth, tokenFuncs), tokenClaims(e, mfa, mfaFuncs)...) {
			ctx := tangine.NewContext()
			ctx.Set("auth", enabled)
			ctx.Set("claims", keys)
			ctx.Set("key", it.Name)
			if score, _ := policy.CheckingTGMFV003(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(d.Path, it.NameSpan, e.Line, e.Col), Message: fmt.Sprintf("%s.%s writes JWT claim %q, which backend.auth.claims does not declare (keys: %s); the server drops it from current-claim", e.Func.Alias, e.Func.Name, it.Name, strings.Join(keys, ", ")), Advice: "Write the claims under the keys backend.auth.claims declares (key of \"key:type\"), or declare the claim"})
		}
	}
	return out
}
