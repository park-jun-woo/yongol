//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what argReads — do 인자가 읽는 맥락 경로 전부. 객체와 배열 안에 든 것도 내려가며 찾는다
package asyncapi

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// argReads returns the context reads in args, arguments of the statement
// e, as references of the operation op.
func argReads(op string, e tangdown.OpExec, args []ast.DoArg) []tangdown.Reference {
	var out []tangdown.Reference
	for _, a := range args {
		out = append(out, argReads(op, e, a.Items)...)
		if a.Kind != ast.CtxArg {
			continue
		}
		steps := []string{a.Value}
		if a.Sub != "" {
			steps = append(steps, a.Sub)
		}
		pos, _ := e.At(a.ValueSpan)
		out = append(out, tangdown.Reference{Doc: op, Kind: tangdown.KindFlow, Steps: steps, Site: siteArgument, Pos: pos})
	}
	return out
}
