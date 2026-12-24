//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what sharedMethods — 두 path item이 함께 가진 HTTP 메서드(정렬)
package openapi

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// sharedMethods returns the HTTP methods both path items define, sorted.
func sharedMethods(a, b *openapi3.PathItem) []string {
	bops := b.Operations()
	var out []string
	for m := range a.Operations() {
		if bops[m] != nil {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return out
}
