//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what schemaProperty — 스키마가 선언한 이름의 property(자기 것, 없으면 allOf 구성원의 것; 없으면 nil)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// schemaProperty returns the property name of s: its own, else the first
// allOf member declaring it (recursively, depth-limited against cycles).
// Nil when none does.
func schemaProperty(s *openapi3.Schema, name string, depth int) *openapi3.SchemaRef {
	if s == nil || depth > 32 {
		return nil
	}
	if p := s.Properties[name]; p != nil && p.Value != nil {
		return p
	}
	for _, m := range s.AllOf {
		if m == nil {
			continue
		}
		if p := schemaProperty(m.Value, name, depth+1); p != nil {
			return p
		}
	}
	return nil
}
