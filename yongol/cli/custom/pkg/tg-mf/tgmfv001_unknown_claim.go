//ff:func feature=tgmf type=rule control=iteration dimension=2
//ff:what TGMFV-001 — 맥락["current-claim"]["x"]의 x가 선언한 클레임 키의 kebab 꼴이 아님(위치: 그 경로)
package tgmf

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	policy "github.com/park-jun-woo/yongol/pkg/tg-mf/internal/tgmf"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmfv001UnknownClaim finds context paths 맥락["current-claim"]["x"],
// in rule and do arguments at any depth, whose x is the kebab-case name of
// no backend.auth.claims key: the generated server fills current-claim
// with the declared claims only, and with manifest.KeyClaims for an
// operation that takes API keys (readsKeys). Nothing is judged without backend.auth.
func tgmfv001UnknownClaim(in *input) []finding {
	var out []finding
	for _, d := range in.Docs {
		known := sortedKeys(claimKebabs(in.Claims))
		if readsKeys(d, in.KeyOps) {
			known = append(known, manifest.KeyClaims...)
		}
		for _, a := range docArgs(d) {
			x := a.Arg
			ctx := tangine.NewContext()
			ctx.Set("auth", in.Auth)
			ctx.Set("root", x.Value)
			ctx.Set("claim", x.Sub)
			ctx.Set("claims", known)
			ctx.Set("contextPath", x.Kind == ast.CtxArg)
			if score, _ := policy.CheckingTGMFV001(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(a.Path, x.ValueSpan, a.Line, a.Col), Message: fmt.Sprintf("맥락[\"current-claim\"][%q] reads a claim backend.auth.claims does not declare (claims: %s)", x.Sub, strings.Join(known, ", ")), Advice: "Read the kebab-case key of a declared claim, or declare the claim in backend.auth.claims"})
		}
	}
	return out
}
