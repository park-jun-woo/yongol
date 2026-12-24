//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what tokenClaims — 실행이 auth.IssueToken·RefreshToken이면 claims 객체 글자의 필드들(객체가 아니거나 다른 함수면 nil)
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// tokenFuncs are the tangstd/auth functions that sign their claims
// argument into a token.
var tokenFuncs = map[string]bool{"IssueToken": true, "RefreshToken": true}

// tokenClaims returns the fields of the claims argument of e when e calls
// a token function (tokenFuncs) of a tangstd/auth alias (auth) with an
// object literal; a claims value read from the context is not judged.
func tokenClaims(e ast.Exec, auth map[string]bool) []ast.DoArg {
	if e.Func == nil || !auth[e.Func.Alias] || !tokenFuncs[e.Func.Name] {
		return nil
	}
	for _, a := range e.Args {
		if a.Name == "claims" && a.Kind == ast.ObjectArg {
			return a.Items
		}
	}
	return nil
}
