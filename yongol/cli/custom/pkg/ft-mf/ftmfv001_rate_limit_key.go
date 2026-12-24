//ff:func feature=ftmf type=rule control=iteration dimension=1
//ff:what FTMFV-001 — backend.rate_limit 키가 어떤 app의 features op도 아니다(생성된 백엔드가 그 키로 아무 요청도 제한하지 않음)
package ftmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/ft-mf/internal/ftmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// ftmfv001RateLimitKey reports every backend.rate_limit key that is no op
// of any features catalog: the generated limiter is looked up by the
// operationId of the request, so the limit never applies.
func ftmfv001RateLimitKey(in *input) []finding {
	operationIDs := sortedKeys(in.Ops)
	var out []finding
	for _, key := range sortedKeys(in.Manifest.Manifest.Backend.RateLimit) {
		ctx := tangine.NewContext()
		ctx.Set("rateLimitKey", key)
		ctx.Set("operationIDs", operationIDs)
		if score, _ := policy.CheckingFTMFV001(ctx, nil); score <= 0 {
			continue
		}
		msg := fmt.Sprintf("backend.rate_limit key %q is not the op of any features catalog, so no request is limited by it", key)
		if in.Unrouted[key] {
			msg = fmt.Sprintf("backend.rate_limit key %q is an op without an HTTP path, so no request is limited by it", key)
		}
		out = append(out, finding{
			Pos:     in.Manifest.Source.At("backend.rate_limit." + key),
			Message: msg,
			Advice:  "write the operationId of the op exactly as in features.yaml and OpenAPI (case-sensitive), or remove the entry",
		})
	}
	return out
}
