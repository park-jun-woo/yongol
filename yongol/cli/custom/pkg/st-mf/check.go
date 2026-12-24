//ff:func feature=stmf type=rule control=sequence
//ff:what Check — app별 STML 사이트·OpenAPI와 manifest를 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package stmf

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every STML ↔ Manifest rule on the STML sites of sites (keyed
// by app name, specs/<app>/frontend; a nil site is an app without a
// frontend), the OpenAPI documents of apis (same keys; they tell which
// operations need a token) and the shared manifest m, and returns the
// diagnostics in position order. A nil m gives no diagnostics. Call it
// with every SSOT parsed and checked without check-level problems.
func Check(sites map[string]*stml.Site, apis map[string]*openapi.Document, m *manifest.Document) []diagnostic.Diagnostic {
	if m == nil || m.Manifest == nil {
		return nil
	}
	in := newInput(sites, apis, m)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
