//ff:func feature=huoa type=util control=sequence
//ff:what openExtra — 스키마가 additionalProperties를 허용하면(true 또는 스키마) 참
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// openExtra reports whether s allows properties it does not list:
// additionalProperties true or a schema.
func openExtra(s *openapi3.Schema) bool {
	ap := s.AdditionalProperties
	return (ap.Has != nil && *ap.Has) || ap.Schema != nil
}
