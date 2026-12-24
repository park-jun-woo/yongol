//ff:func feature=cli type=command control=sequence
//ff:what checkMFA — 2단계 인증을 켠 프로젝트의 모든 app에 걸친 검사: 제한 토큰 op의 security(OAV-009), 빠진 로그인 단계(TGMFV-005)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/tg-mf"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkMFA runs the checks two-factor login (manifest backend.auth.mfa)
// needs over every app: openapi.CheckTokenTypes and tgmf.CheckMFA, each
// when the SSOTs it reads have no check-level diagnostic in single. With
// two-factor login off it gives nothing.
func checkMFA(fs *yongol.Fullstack, single []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if fs.Manifest == nil || !generableFor(single, "MF") || !manifest.Resolve(fs.Manifest.Manifest).MFA {
		return nil
	}
	var out []diagnostic.Diagnostic
	if generableFor(single, "OA") {
		out = append(out, openapi.CheckTokenTypes(appAPIs(fs))...)
	}
	if generableFor(single, "TG", "YG") {
		var sets []*tangdown.Set
		for _, app := range fs.Apps {
			sets = append(sets, app.Services)
		}
		out = append(out, tgmf.CheckMFA(sets, fs.Manifest)...)
	}
	return out
}
