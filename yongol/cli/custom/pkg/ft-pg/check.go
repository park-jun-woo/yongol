//ff:func feature=ftpg type=rule control=sequence
//ff:what Check — app 하나의 features 카탈로그와 DB별 DDL 테이블을 교차 규칙(FTPGV-*) 표 전체로 검사한다
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Features ↔ DDL cross rule and returns the diagnostics
// in position order. f is the features catalog of one app
// (specs/<app>/features.yaml); tables holds the DDL tables of every
// database (shared, keyed by the specs/dbs/<DB>/ folder name). Both must
// come from parses without check-level diagnostics. A nil f or nil tables
// give no diagnostics.
func Check(f *features.Document, tables map[string][]schema.Table) []diagnostic.Diagnostic {
	if f == nil || tables == nil {
		return nil
	}
	in := newInput(f, tables)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
