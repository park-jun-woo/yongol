//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what tokenClaims — 실행이 별칭들의 정해진 함수(auth.IssueToken·RefreshToken, yongol/mfa의 do)를 부르면 claims 객체 글자의 필드들(객체가 아니거나 다른 함수면 nil)
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// tokenFuncs are the tangstd/auth functions that sign their claims
// argument into a token.
var tokenFuncs = map[string]bool{"IssueToken": true, "RefreshToken": true}

// mfaFuncs are the yongol/mfa functions whose claims argument becomes the
// claims of a token (or names its user by the same keys).
var mfaFuncs = map[string]bool{"Next": true, "Start": true, "Confirm": true, "Verify": true, "UseBackupCode": true, "RegenerateBackupCodes": true, "Disable": true}

// tokenClaims returns the fields of the claims argument of e when e calls
// one of the functions funcs of an alias of aliases with an
// object literal; a claims value read from the context is not judged.
func tokenClaims(e ast.Exec, aliases, funcs map[string]bool) []ast.DoArg {
	if e.Func == nil || !aliases[e.Func.Alias] || !funcs[e.Func.Name] {
		return nil
	}
	for _, a := range e.Args {
		if a.Name == "claims" && a.Kind == ast.ObjectArg {
			return a.Items
		}
	}
	return nil
}
