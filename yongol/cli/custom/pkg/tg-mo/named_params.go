//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what namedParams — 쿼리의 이름 있는 매개변수(같은 이름은 하나, 처음 나온 순)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// namedParams returns the distinct named parameters of q (@x,
// sqlc.arg, sqlc.narg, sqlc.slice) in order of first occurrence; a name
// with any sqlc.narg occurrence is nullable. $N parameters are left out.
func namedParams(q *schema.Query) []queryParam {
	var out []queryParam
	at := map[string]int{}
	for _, p := range q.Params {
		if p.Style == schema.ParamPositional {
			continue
		}
		i, seen := at[p.Name]
		if !seen {
			i, at[p.Name] = len(out), len(out)
			out = append(out, queryParam{Name: p.Name})
		}
		out[i].Nullable = out[i].Nullable || p.Style == schema.ParamNarg
	}
	return out
}
