//ff:func feature=generate type=util control=iteration dimension=1
//ff:what usesQueue — features에 발행이나 구독이 하나라도 있는지(main이 큐를 연다)
package generate

import "github.com/park-jun-woo/yongol/pkg/features"

// usesQueue reports whether any op of f publishes or any feature
// subscribes: the generated main then starts the queue. A nil catalog
// uses none.
func usesQueue(f *features.Document) bool {
	if f == nil {
		return false
	}
	for _, ft := range f.Features {
		if len(ft.Topics) > 0 || publishes(ft.Ops) {
			return true
		}
	}
	return false
}
