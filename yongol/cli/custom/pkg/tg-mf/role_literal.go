//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what roleLiteral — 규칙이 policy.IsInRole을 쓰면 그 role 글자 인자(글자가 아니거나 다른 함수면 false)
package tgmf

import "github.com/tangine/tangcore/go/pkg/ast"

// roleLiteral returns the role argument of r when r uses IsInRole of a
// tangstd/policy alias (policy) and the argument is a string literal.
func roleLiteral(r ast.InlineRule, policy map[string]bool) (ast.DoArg, bool) {
	if r.Using == nil || !policy[r.Using.Alias] || r.Using.Name != "IsInRole" {
		return ast.DoArg{}, false
	}
	for _, a := range r.Args {
		if a.Name == "role" && a.Kind == ast.StringArg {
			return a, true
		}
	}
	return ast.DoArg{}, false
}
