//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what argParam — do 인자가 들어가는 쿼리 매개변수 이름(매개변수 하나면 그것, 아니면 squash 이름이 같은 것)
package tgmo

import "github.com/tangine/tangcore/go/pkg/ast"

// argParam returns the parameter of ps argument a goes to in the
// generated model do: the only parameter of a one-parameter query, else
// the one whose squashed name matches (convert.Fit). ok is false when
// none matches (TGMOV-002).
func argParam(ps []queryParam, a ast.DoArg) (string, bool) {
	if len(ps) == 1 {
		return ps[0].Name, true
	}
	for _, p := range ps {
		if squash(p.Name) == squash(a.Name) {
			return p.Name, true
		}
	}
	return "", false
}
