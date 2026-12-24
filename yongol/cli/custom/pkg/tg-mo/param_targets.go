//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what paramTargets — 쿼리의 이름 있는 매개변수마다 꼴(sqlc.slice는 array, $N이 있거나 파싱 못 하면 nil)
package tgmo

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// paramTargets returns the target kind of every named parameter of q
// whose kind is known: array for sqlc.slice, else numberTarget over the
// parse tree against the DDL tables of q's database. Nil when q has a $N
// parameter or does not parse.
func paramTargets(q *schema.Query, tables []schema.Table) map[string]targetKind {
	if positionalParams(q) > 0 {
		return nil
	}
	s, names, ok := scanQuery(q)
	if !ok {
		return nil
	}
	out := map[string]targetKind{}
	for i, name := range names {
		if slices.ContainsFunc(q.Params, func(p schema.QueryParam) bool { return p.Name == name && p.Style == schema.ParamSlice }) {
			out[name] = targetArray
			continue
		}
		if t := s.numberTarget(i+1, q, tables); t != targetUnknown {
			out[name] = t
		}
	}
	return out
}
