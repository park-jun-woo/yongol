//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what Check — app마다 STML 사이트(fetch·action·logout·컴포넌트 계약)를 같은 app OpenAPI 문서와 대조한다
package stoa

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check compares the STML site of an app (specs/<app>/frontend) with the
// OpenAPI document of the same app (specs/<app>/api/openapi.yaml); both
// maps are keyed by the app name. It checks the operations data-fetch,
// data-action and data-logout name, the data-in keys and values against
// the parameters and the request body, the data-out results against the
// 2xx response, the value types against the component contracts and the
// $ref of the contracts against the schemas. An app without a site or
// without a loaded document is skipped. Run it only on sites and
// documents that parsed and checked without a check-level diagnostic.
func Check(sites map[string]*stml.Site, apis map[string]*openapi.Document) []diagnostic.Diagnostic {
	in := newInput(sites, apis)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
