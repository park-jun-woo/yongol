//ff:func feature=huoa type=util control=sequence
//ff:what isScalar — 스키마 타입이 정해져 있고 객체도 배열도 아니면 참
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// isScalar reports whether s has a type and that type admits neither an
// object nor an array (string, integer, number, boolean, null).
func isScalar(s *openapi3.Schema) bool {
	return s.Type != nil && !s.Type.IsEmpty() && !s.Type.Includes("object") && !s.Type.Includes("array")
}
