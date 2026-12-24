//ff:func feature=tgmf type=rule control=iteration dimension=2
//ff:what TGMFV-006 — backend.auth.mfa.issue_refresh의 값과 2단계를 마치고 토큰을 내는 업무의 RefreshToken 호출이 어긋남(위치: 토큰 발급 함수)
package tgmf

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// tgmfv006MFARefresh compares backend.auth.mfa.issue_refresh with the
// endpoints that finish two-factor login: they call Verify, UseBackupCode
// or Confirm of yongol/mfa and sign a token (mfaRefreshFinding). Nothing is
// judged when two-factor login is off or issue_refresh is not declared.
func tgmfv006MFARefresh(in *input) []finding {
	if in.IssueRefresh == nil {
		return nil
	}
	var out []finding
	for _, d := range in.Docs {
		mfa, auth := seeAliases(d.AST, tangdown.PathMFA), seeAliases(d.AST, "tangstd/auth")
		for _, ep := range d.AST.Provides {
			if firstCall(ep.Execs, mfa, "Verify", "UseBackupCode", "Confirm") == nil {
				continue
			}
			out = append(out, mfaRefreshFinding(d.Path, *in.IssueRefresh, firstCall(ep.Execs, auth, "IssueToken"), firstCall(ep.Execs, auth, "RefreshToken"))...)
		}
	}
	return out
}
