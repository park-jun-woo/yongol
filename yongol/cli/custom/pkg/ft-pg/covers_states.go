//ff:func feature=ftpg type=util control=iteration dimension=1
//ff:what coversStates — 값 목록이 features 상태 이름을 모두 담는가
package ftpg

import (
	"slices"

	"github.com/park-jun-woo/yongol/pkg/features"
)

// coversStates reports whether vals holds the name of every state of
// states.
func coversStates(vals []string, states []features.State) bool {
	for _, s := range states {
		if !slices.Contains(vals, s.Name) {
			return false
		}
	}
	return true
}
