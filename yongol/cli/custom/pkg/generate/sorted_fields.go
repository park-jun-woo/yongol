//ff:func feature=generate type=util control=sequence
//ff:what sortedFields — 클레임 필드 이름을 정렬해 돌려준다
package generate

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func sortedFields(claims map[string]manifest.Claim) []string {
	return slices.Sorted(maps.Keys(claims))
}
