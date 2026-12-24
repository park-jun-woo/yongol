//ff:func feature=manifest type=rule control=sequence
//ff:what holds — 불변식 warrant: 반박이 없으면 선다(prima facie)
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// holds is the warrant of every invariant. An invariant is asserted prima
// facie; only rebuttals (counters) bring it down.
func holds(tangine.Context, tangine.Backing) (float64, any) {
	return 1, nil
}
