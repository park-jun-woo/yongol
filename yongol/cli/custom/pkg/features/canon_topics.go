//ff:func feature=features type=util control=iteration dimension=2
//ff:what canonTopics — feature의 구독 토픽을 해시용으로 handle 순 사본으로, data 테이블은 used에 더한다
package features

import (
	"slices"
	"strings"
)

// canonTopics returns the topics of a feature sorted by handle (nil or empty
// when there are none) and adds the tables their data names to used.
func canonTopics(ts []Topic, used map[string]bool) []Topic {
	out := slices.Clone(ts)
	for _, t := range ts {
		for table := range t.Data {
			used[table] = true
		}
	}
	slices.SortStableFunc(out, func(a, b Topic) int { return strings.Compare(a.Handle, b.Handle) })
	return out
}
