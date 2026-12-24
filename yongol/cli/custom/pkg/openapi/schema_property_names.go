//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what schemaPropertyNames — 스키마가 선언한 property 이름(allOf 구성원의 것까지 합침)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// schemaPropertyNames adds to names the properties s declares, its own and
// those of its allOf members (recursively, depth-limited against cycles).
func schemaPropertyNames(s *openapi3.Schema, names map[string]bool, depth int) {
	if s == nil || depth > 32 {
		return
	}
	for name := range s.Properties {
		names[name] = true
	}
	for _, m := range s.AllOf {
		if m != nil {
			schemaPropertyNames(m.Value, names, depth+1)
		}
	}
}
