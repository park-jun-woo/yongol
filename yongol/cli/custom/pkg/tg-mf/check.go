//ff:func feature=tgmf type=rule control=sequence
//ff:what Check — 한 app의 TANGDOWN 문서와 manifest(클레임·역할 어휘)를 교차 검사한다(규칙 표를 돌려 진단을 모으고 위치 순으로 정렬)
package tgmf

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check runs every TANGDOWN ↔ Manifest rule on the TANGDOWN documents of s (one
// app, specs/<app>/services) and the manifest m (backend.auth.claims and
// the root roles, shared by every app), and returns the diagnostics in
// position order. keyOps are the operations of the app that take API keys
// (empty without backend.auth.api_key). A nil s or nil m gives no diagnostics; documents that
// failed to parse are skipped. Call it with both SSOTs parsed and checked
// without check-level problems.
func Check(s *tangdown.Set, m *manifest.Manifest, keyOps map[string]bool) []diagnostic.Diagnostic {
	if s == nil || m == nil {
		return nil
	}
	in := newInput(s, m, keyOps)
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		return ground.Positioned(r.ID, r.Detect(in))
	})
}
