//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditParamNames — 쿼리의 이름 있는 매개변수 이름들(처음 나온 순, 겹침 없음)
package cli

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// auditParamNames returns the distinct names of the named parameters of q
// in order of first occurrence.
func auditParamNames(q *schema.Query) []string {
	var out []string
	for _, p := range q.Params {
		if p.Style != schema.ParamPositional && !slices.Contains(out, p.Name) {
			out = append(out, p.Name)
		}
	}
	return out
}
