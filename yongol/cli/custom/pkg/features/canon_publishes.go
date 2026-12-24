//ff:func feature=features type=util control=sequence
//ff:what canonPublishes — op의 발행 목록을 해시용으로 토픽 순 사본으로
package features

import (
	"slices"
	"strings"
)

// canonPublishes returns the publishes of an op sorted by topic, nil or
// empty when there are none (the canonical op then omits the key).
func canonPublishes(ps []Publish) []Publish {
	out := slices.Clone(ps)
	slices.SortStableFunc(out, func(a, b Publish) int { return strings.Compare(a.Topic, b.Topic) })
	return out
}
