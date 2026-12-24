//ff:func feature=ftoa type=rule control=iteration dimension=1
//ff:what FTOAV-003 — 이름이 맞는 짝에서 features public과 OpenAPI 실효 보안이 어긋난다(위치: operation security 또는 메서드 키)
package ftoa

import (
	policy "github.com/park-jun-woo/yongol/pkg/ft-oa/internal/ftoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftoav003PublicSecurity finds operations whose features op disagrees on
// whether a token is needed: public: true with non-empty effective
// security, or public false with empty effective security. Only pairs
// matched by operationId are judged; an unmatched side is already
// FTOAV-001 or FTOAV-002. The operation's security (else its method key)
// is where it is reported.
func ftoav003PublicSecurity(in *input) []finding {
	ops := map[string]featureOp{}
	for _, op := range in.Ops {
		ops[op.ID] = op
	}
	var out []finding
	for _, o := range in.Operations {
		op, ok := ops[o.ID]
		ctx := tangine.NewContext()
		ctx.Set("public", op.Public)
		ctx.Set("anonymous", o.Anonymous)
		ctx.Set("apiID", o.ID)
		ctx.Set("featureFound", ok)
		if score, _ := policy.CheckingFTOAV003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, publicMismatch(o, op))
	}
	return out
}
