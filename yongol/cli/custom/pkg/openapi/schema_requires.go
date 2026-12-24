//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what schemaRequires — 스키마(자기 것과 allOf 구성원)의 required에 이름이 있는가
package openapi

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// schemaRequires reports whether name is in the required list of s or of
// one of its allOf members (recursively, depth-limited against cycles).
func schemaRequires(s *openapi3.Schema, name string, depth int) bool {
	if s == nil || depth > 32 {
		return false
	}
	if slices.Contains(s.Required, name) {
		return true
	}
	for _, m := range s.AllOf {
		if m != nil && schemaRequires(m.Value, name, depth+1) {
			return true
		}
	}
	return false
}
