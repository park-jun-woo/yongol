//ff:func feature=oatg type=rule control=sequence
//ff:what Check — app 하나의 OpenAPI 문서와 같은 app TANGDOWN 문서 집합을 교차 규칙(OATGV-*) 표 전체로 검사한다
package oatg

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every OpenAPI ↔ TANGDOWN cross rule over the parsed TANGDOWN
// profile documents of one app (set, tangdown.ParseDir of specs/<app>/services)
// and apis, which maps the app name to its OpenAPI document. A nil set gives no
// diagnostics; a nil document, one without a model, or a TANGDOWN document
// that failed to parse is skipped. Callers run it only when both SSOTs
// are free of check-level parse and validate diagnostics. sites is the STML
// site of the same app, given only when it parsed and passed stml.Check and
// stoa.Check without a check-level diagnostic: with one app and one site, a
// query parameter the page at the route of its GET operation reads is not
// unread (OATGL-001). Any other number of apps or sites is ignored. The
// diagnostics are validate-phase, their level from the code letter,
// sorted by position.
func Check(set *tangdown.Set, apis map[string]*openapi.Document, catalogs map[string]bool, sites ...*stml.Site) []diagnostic.Diagnostic {
	if set == nil {
		return nil
	}
	in := newInput(set, apis)
	in.Catalogs = catalogs
	if len(apis) == 1 && len(sites) == 1 {
		in.Site = sites[0]
	}
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Findings(in))
	})
}
