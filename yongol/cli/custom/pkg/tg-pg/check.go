//ff:func feature=tgpg type=rule control=sequence
//ff:what Check — 자원 문서(TANGDOWN)와 DB별 DDL 테이블을 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package tgpg

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every TANGDOWN ↔ DDL rule on the resource documents of s (one
// app, specs/<app>/services) and the DDL tables of every database
// (shared, keyed by the specs/dbs/<DB>/ folder name) and returns the diagnostics in position order. A nil s or nil tables
// gives no diagnostics; documents that failed to parse are skipped.
// Call it with both SSOTs parsed without check-level problems.
func Check(s *tangdown.Set, tables map[string][]schema.Table) []diagnostic.Diagnostic {
	if s == nil || tables == nil {
		return nil
	}
	in := newInput(s, tables)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
