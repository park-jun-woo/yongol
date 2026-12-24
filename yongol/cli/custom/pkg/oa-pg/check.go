//ff:func feature=oapg type=rule control=sequence
//ff:what Check — app별 OpenAPI와 DB별 DDL 테이블을 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package oapg

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every OpenAPI ↔ DDL rule on the OpenAPI documents of apis
// (keyed by app name, specs/<app>/api/openapi.yaml) and the DDL tables of
// every database (shared, keyed by the specs/dbs/<DB>/ folder name) and
// returns the diagnostics in position order. Nil apis or nil tables give
// no diagnostics. Call it with both SSOTs parsed without check-level
// problems.
func Check(apis map[string]*openapi.Document, tables map[string][]schema.Table) []diagnostic.Diagnostic {
	if apis == nil || tables == nil {
		return nil
	}
	in := newInput(apis, tables)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Findings(in))
	})
}
