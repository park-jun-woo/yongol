//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what unmatchedArgs — 매개변수 없음·이름 있는 매개변수 둘 이상 쿼리에서 어느 매개변수와도 이름이 안 맞는 do 인자(위치: 인자 이름)
package tgmo

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// unmatchedArgs returns the arguments of c that match no parameter of its
// query by squashed name. Judged only for a query with no parameter or two
// or more named parameters, no $N parameter, and a non-batch, non-copyfrom command.
func unmatchedArgs(path string, c call) []finding {
	ps := namedParams(c.Query)
	positional := positionalParams(c.Query)
	names, set := paramNames(ps)
	have := "the query has no parameters"
	if len(names) > 0 {
		have = "parameters: " + strings.Join(names, ", ")
	}
	parameters := sortedKeys(set)
	var out []finding
	for _, a := range c.Exec.Args {
		ctx := tangine.NewContext()
		ctx.Set("argument", squash(a.Name))
		ctx.Set("parameters", parameters)
		ctx.Set("command", string(c.Query.Cmd))
		ctx.Set("named", len(ps))
		ctx.Set("positional", positional)
		if score, _ := policy.CheckingTGMOV002(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: spanPos(path, a.NameSpan, c.Exec.Line, c.Exec.Col), Message: fmt.Sprintf("argument %s of %s matches no parameter of query %s (%s)", a.Name, funcName(c.Exec), c.Query.Name, have), Advice: "Name the argument after a parameter in kebab-case (@user_id → user-id), or drop it"})
	}
	return out
}
