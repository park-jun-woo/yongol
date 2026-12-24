//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what execKeyNames — do 문장의 인자 이름·맥락 인자 키·출력 키·출력 이름(소스 순서)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// execKeyNames lists the names of e the profile writes in kebab-case, in
// source order: each argument name with, for a ctx argument, its keys,
// then each output's keys and name.
func execKeyNames(e ast.Exec) []string {
	var out []string
	for _, a := range e.Args {
		out = append(out, a.Name)
		if a.Kind == ast.CtxArg {
			out = append(out, a.Value)
		}
		if a.Sub != "" && !(a.Kind == ast.CtxArg && a.Value == "judgments") {
			out = append(out, a.Sub)
		}
	}
	for _, o := range e.Outputs {
		out = append(out, o.Key)
		if o.Sub != "" {
			out = append(out, o.Sub)
		}
		out = append(out, o.Name)
	}
	return out
}
