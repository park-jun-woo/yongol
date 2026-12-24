//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what missingParams — 이름 있는 매개변수 둘 이상 쿼리에서 do 인자가 채우지 않는 narg 아닌 매개변수(위치: 부른 함수)
package tgmo

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// missingParams returns the parameters of c's query, other than
// sqlc.narg ones, that no argument of c supplies by squashed name.
// Judged only for a query with two or more named parameters, no $N
// parameter, and a non-batch, non-copyfrom command.
func missingParams(path string, c call) []finding {
	ps := namedParams(c.Query)
	positional := positionalParams(c.Query)
	args := sortedKeys(argNames(c.Exec))
	var out []finding
	for _, p := range ps {
		ctx := tangine.NewContext()
		ctx.Set("parameter", squash(p.Name))
		ctx.Set("arguments", args)
		ctx.Set("nullable", p.Nullable)
		ctx.Set("command", string(c.Query.Cmd))
		ctx.Set("named", len(ps))
		ctx.Set("positional", positional)
		if score, _ := policy.CheckingTGMOV003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: funcPos(path, c.Exec), Message: fmt.Sprintf("%s supplies no argument for parameter %s of query %s", funcName(c.Exec), p.Name, c.Query.Name), Advice: fmt.Sprintf("Add the argument %s, or make the parameter sqlc.narg(%s) when NULL is meant", kebabName(p.Name), p.Name)})
	}
	return out
}
