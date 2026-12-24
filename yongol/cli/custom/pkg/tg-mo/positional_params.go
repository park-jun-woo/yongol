//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what positionalParams — 쿼리의 $N 매개변수 수(같은 N은 하나)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// positionalParams returns the number of distinct $N parameters of q.
func positionalParams(q *schema.Query) int {
	seen := map[int]bool{}
	for _, p := range q.Params {
		if p.Style == schema.ParamPositional {
			seen[p.Number] = true
		}
	}
	return len(seen)
}
