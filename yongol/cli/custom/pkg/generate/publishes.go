//ff:func feature=generate type=util control=iteration dimension=1
//ff:what publishes — op 가운데 발행하는 것이 있는지
package generate

import "github.com/park-jun-woo/yongol/pkg/features"

// publishes reports whether any of ops lists a publish.
func publishes(ops []features.Op) bool {
	for _, op := range ops {
		if len(op.Publish) > 0 {
			return true
		}
	}
	return false
}
