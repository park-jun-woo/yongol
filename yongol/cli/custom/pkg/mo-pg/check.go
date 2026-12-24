//ff:func feature=mopg type=rule control=sequence
//ff:what Check — DB마다 모델 쿼리와 DDL 테이블을 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package mopg

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Models ↔ DDL rule on the DDL tables and the model
// queries of each database (both keyed by the dbs/<DB>/ folder name) and
// returns the diagnostics in position order. A nil map gives no
// diagnostics, and a database present in only one map is not judged.
// Call it with both SSOTs parsed without check-level problems.
func Check(tables map[string][]schema.Table, queries map[string][]schema.Query) []diagnostic.Diagnostic {
	if tables == nil || queries == nil {
		return nil
	}
	in := newInput(tables, queries)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Findings(in))
	})
}
