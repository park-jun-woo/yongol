//ff:func feature=tgmf type=util control=selection
//ff:what mfaRefreshFinding — 2단계를 마치는 업무 하나의 토큰 발급이 issue_refresh와 어긋나면 그 불일치
package tgmf

import (
	"github.com/tangine/tangcore/go/pkg/ast"
)

// mfaRefreshFinding compares issue_refresh (want) with the token calls of
// one endpoint of the document at path: access is its IssueToken and
// refresh its RefreshToken, nil when it does not call them. An endpoint
// that signs no token (it only asks for a code again) has no finding.
func mfaRefreshFinding(path string, want bool, access, refresh *ast.Exec) []finding {
	switch {
	case want && access != nil && refresh == nil:
		return []finding{{
			Pos:     spanPos(path, access.Func.Span, access.Line, access.Col),
			Message: "backend.auth.mfa.issue_refresh is true, but this login finishes without a RefreshToken",
			Advice:  "Sign the claims of the second factor with RefreshToken of tangstd/auth too, or set issue_refresh: false",
		}}
	case !want && refresh != nil:
		return []finding{{
			Pos:     spanPos(path, refresh.Func.Span, refresh.Line, refresh.Col),
			Message: "backend.auth.mfa.issue_refresh is false, but this login finishes with a RefreshToken",
			Advice:  "Remove the RefreshToken call, or set issue_refresh: true",
		}}
	}
	return nil
}
