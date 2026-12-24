//ff:func feature=tgmo type=rule control=sequence
//ff:what Check — TANGDOWN 문서와 DB별 모델 쿼리(TGMOV-010은 DDL 테이블·OpenAPI·manifest 클레임도)를 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every TANGDOWN ↔ Models rule on the documents of s (one app,
// specs/<app>/services) and the model queries of every database (shared,
// keyed by the specs/dbs/<DB>/ folder name) and returns the diagnostics
// in position order. A nil s or nil queries gives no diagnostics;
// documents that failed to parse are skipped. Call it with both SSOTs
// parsed without check-level problems.
//
// TGMOV-010 traces argument values further, through the DDL tables of
// every database (keyed like queries), the OpenAPI document of the app
// (apis, keyed by the app name) and the manifest backend.auth.claims.
// Pass each only when its
// SSOT parsed without check-level problems, else nil: a source that is
// not given leaves the values it would give untraced, and so not judged.
func Check(s *tangdown.Set, queries map[string][]schema.Query, tables map[string][]schema.Table, apis map[string]*openapi.Document, claims map[string]manifest.Claim) []diagnostic.Diagnostic {
	if s == nil || queries == nil {
		return nil
	}
	in := newInput(s, queries, tables, apis, claims)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
