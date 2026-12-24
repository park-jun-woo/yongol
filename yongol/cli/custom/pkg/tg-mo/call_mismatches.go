//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what callMismatches — yongol/model do 호출 하나에서 값 꼴이 매개변수 꼴에 안 맞는 인자들($N 쿼리·인자 수가 틀린 단일 매개변수 쿼리·안 맞는 이름은 건너뜀)
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// callMismatches returns the arguments of c whose value kind does not
// fit the kind of the parameter they go to (TGMOV-010). A query with a $N
// parameter, a one-parameter query called with other than one argument
// (TGMOV-004) and arguments that match no parameter (TGMOV-002) are not
// judged.
func callMismatches(path string, c call, writers map[string][]*schema.Query, in *input) []finding {
	ps := namedParams(c.Query)
	positional := positionalParams(c.Query)
	targets := paramTargets(c.Query, in.Tables[c.Query])
	var out []finding
	for _, a := range c.Exec.Args {
		p, ok := argParam(ps, a)
		v := argKind(a, c, writers, in)
		ctx := tangine.NewContext()
		ctx.Set("command", string(c.Query.Cmd))
		ctx.Set("arguments", len(c.Exec.Args))
		ctx.Set("parameters", len(ps)+positional)
		ctx.Set("positional", positional)
		ctx.Set("parameterFound", ok)
		ctx.Set("typePair", string(targets[p])+"<-"+string(v))
		if score, _ := policy.CheckingTGMOV010(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, mismatchFinding(path, c, a, p, targets[p], v))
	}
	return out
}
