//ff:func feature=tgmf type=rule control=sequence
//ff:what CheckMFA — 2단계 인증을 켰는데 로그인에 꼭 필요한 yongol/mfa의 do를 어느 app의 업무도 부르지 않으면 TGMFV-005(위치: backend.auth.mfa)
package tgmf

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckMFA is the rule over the TANGDOWN documents of every app (sets) and
// the shared manifest m: with two-factor login on, some endpoint calls
// each do without which it is not complete (tangdown.MissingMFACalls,
// TGMFV-005). An app without documents may be nil in sets. Call it with
// both SSOTs checked without check-level problems.
func CheckMFA(sets []*tangdown.Set, m *manifest.Document) []diagnostic.Diagnostic {
	if m == nil || m.Manifest == nil || !manifest.Resolve(m.Manifest).MFA {
		return nil
	}
	missing := tangdown.MissingMFACalls(sets)
	if len(missing) == 0 {
		return nil
	}
	return ground.Positioned(CodeTGMFV005, []finding{{
		Pos:     m.Source.At("backend.auth.mfa"),
		Message: fmt.Sprintf("two-factor login is on, but no operation calls %s of %s", strings.Join(missing, ", "), tangdown.PathMFA),
		Advice:  "Write the operations of the login (tangdown GRAMMAR.md, yongol/mfa), or set backend.auth.mfa.enabled: false",
	}})
}
