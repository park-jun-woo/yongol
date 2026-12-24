//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what runRules — 고른 규칙 세트의 규칙을 차례로 돌려 진단을 모은다
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// runRules runs every rule of rules on the loaded document t, in order.
func runRules(rules []rule, path string, t *openapi3.T) []diagnostic.Diagnostic {
	return ground.Evaluate(check.InspectRules, rules, false, func(r rule) []diagnostic.Diagnostic {
		return r.check(path, t)
	})
}
