//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what manifestTraces — 불변식·수준별로 독립 평가하고 보고용 우선순위만 결합한다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

func manifestTraces(rs []rule, f *Facts) ([]tangine.TraceEntry, error) {
	groups := map[node][]rule{}
	var keys []node
	for _, r := range rs {
		if !r.Graph {
			continue
		}
		k := node{Kind: kindInvariant, Name: string(r.Invariant), Level: string(r.level())}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		r.Supersedes = nil
		groups[k] = append(groups[k], r)
	}
	ctx := tangine.NewContext()
	ctx.Set(factsKey, f)
	excluded, err := priorityExclusions(rs, ctx)
	if err != nil {
		return nil, err
	}
	var entries []tangine.TraceEntry
	for _, key := range keys {
		_, trace, err := buildGraph(groups[key], key).g.Run(ctx)
		if err != nil {
			return nil, err
		}
		for _, entry := range trace.All() {
			n := nodeOf(entry.Backing)
			if n.Kind == kindRule {
				entry.Excluded = excluded[RuleID(n.Name)]
			}
			entries = append(entries, entry)
		}
	}
	return entries, nil
}
