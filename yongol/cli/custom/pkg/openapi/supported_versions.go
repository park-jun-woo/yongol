//ff:func feature=openapi type=rule control=sequence
//ff:what supportedVersions — ruleSets의 키(지원하는 openapi 버전)를 정렬해 돌려준다
package openapi

import (
	"maps"
	"slices"
)

// supportedVersions returns the `openapi:` versions that have a rule set,
// sorted.
func supportedVersions() []string {
	return slices.Sorted(maps.Keys(ruleSets()))
}
