//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what successCodes — 응답 코드 중 2xx를 200, 201, 202, 나머지(이름 순) 순으로
package stoa

import (
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// successCodes returns the 2xx keys of resps: 200, 201 and 202 first, then
// the other 2xx keys (2XX included) in name order.
func successCodes(resps map[string]*openapi3.ResponseRef) []string {
	first := []string{"200", "201", "202"}
	var out []string
	for _, code := range first {
		if resps[code] != nil {
			out = append(out, code)
		}
	}
	for _, code := range slices.Sorted(maps.Keys(resps)) {
		if strings.HasPrefix(code, "2") && !slices.Contains(first, code) {
			out = append(out, code)
		}
	}
	return out
}
