//ff:func feature=pgmf type=rule control=sequence
//ff:what Check — manifest 인증(사용자 테이블·클레임·역할)과 DB별 DDL 테이블을 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package pgmf

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every DDL ↔ Manifest rule on the parsed manifest doc (its
// backend.auth user_table and claims, and its root roles) and the DDL
// tables of every database (keyed by the specs/dbs/<DB>/ folder name), and
// returns the diagnostics in position order. A nil doc, a manifest without
// backend.auth, or nil tables gives no diagnostics. Call it with both SSOTs
// parsed and checked without check-level problems.
func Check(doc *manifest.Document, tables map[string][]schema.Table) []diagnostic.Diagnostic {
	if doc == nil || doc.Manifest == nil || doc.Manifest.Backend.Auth == nil || tables == nil {
		return nil
	}
	in := newInput(doc, tables)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
