//ff:func feature=manifest type=rule control=iteration dimension=2
//ff:what priorityExclusions — 우선순위에 참여하는 위반의 존재를 판정하고 가려진 규칙을 수집한다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

func priorityExclusions(rs []rule, ctx tangine.Context) (map[RuleID]bool, error) {
	participants := map[RuleID]bool{}
	for _, r := range rs {
		for _, id := range r.Supersedes {
			participants[id] = true
			participants[r.ID] = true
		}
	}
	if len(participants) == 0 {
		return nil, nil
	}
	var selected []rule
	for _, r := range rs {
		if participants[r.ID] {
			selected = append(selected, r)
		}
	}
	gr := buildGraph(selected, node{Kind: kindInvariant, Name: "priority rules satisfied", Level: "check"})
	_, trace, err := gr.g.Run(ctx)
	if err != nil {
		return nil, err
	}
	excluded := map[RuleID]bool{}
	for _, e := range trace.All() {
		if e.Excluded {
			excluded[RuleID(nodeOf(e.Backing).Name)] = true
		}
	}
	return excluded, nil
}
