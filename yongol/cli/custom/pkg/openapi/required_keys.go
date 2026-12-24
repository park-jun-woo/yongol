//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what requiredKeys — 보안 요구 하나가 부르는 API 키 스킴 이름들(이름 순)
package openapi

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

func requiredKeys(schemes openapi3.SecuritySchemes, req openapi3.SecurityRequirement) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(req)) {
		if keyHeader(schemes[name]) != "" {
			out = append(out, name)
		}
	}
	return out
}
