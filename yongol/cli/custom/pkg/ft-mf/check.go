//ff:func feature=ftmf type=rule control=sequence
//ff:what Check — 모든 app의 features 카탈로그와 manifest를 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package ftmf

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every Features ↔ Manifest rule on the features catalogs of
// fts (keyed by app name, specs/<app>/features.yaml; a nil catalog is an
// app without one) and the shared manifest m, and returns the diagnostics
// in position order. A nil m gives no diagnostics. Call it with every
// SSOT parsed and checked without check-level problems.
func Check(fts map[string]*features.Document, m *manifest.Document) []diagnostic.Diagnostic {
	if m == nil || m.Manifest == nil {
		return nil
	}
	in := newInput(fts, m)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
