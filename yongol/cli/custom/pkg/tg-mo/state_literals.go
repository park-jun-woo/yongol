//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what stateLiterals — model do 하나가 판정한 전이 테이블의 상태 열에 넣는 문자열 리터럴 인자 중 그 전이들의 to가 아닌 것
package tgmo

import (
	"fmt"
	"maps"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stateLiterals returns the string literal arguments of model do c that
// go to a parameter its UPDATE query assigns to the state column of a
// table whose transitions the document judges (tos: table → target
// states), when the literal is none of those targets. Tables whose state
// column is unknown are skipped.
func stateLiterals(path string, c call, tos map[string][]string, cols map[string]string) []finding {
	ps := namedParams(c.Query)
	var out []finding
	for _, t := range slices.Sorted(maps.Keys(tos)) {
		to := tos[t]
		params := stateParams(c.Query, t, cols[t])
		for _, a := range c.Exec.Args {
			p, ok := argParam(ps, a)
			ctx := tangine.NewContext()
			ctx.Set("column", cols[t])
			ctx.Set("parameterFound", ok)
			ctx.Set("parameter", p)
			ctx.Set("stateParameters", params)
			ctx.Set("literal", a.Value)
			ctx.Set("stringLiteral", a.Kind == ast.StringArg)
			ctx.Set("destinations", to)
			if score, _ := policy.CheckingTGMOV011(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(path, a.ValueSpan, c.Exec.Line, c.Exec.Col), Message: fmt.Sprintf("%s sets state column %s of %s to %q, but the operation judges only transitions to %q", funcName(c.Exec), cols[t], t, a.Value, to), Advice: "Write the target state of the judged transition (the B of the \"A → B\" case), or judge the transition to this state instead"})
		}
	}
	return out
}
