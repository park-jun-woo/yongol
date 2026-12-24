//ff:func feature=oatg type=util control=selection
//ff:what bodyInput — 요청 본문에서 그 이름이 가리키는 스키마: 객체가 아닌 본문은 body, 객체 본문은 속성(allOf 포함, 없으면 nil)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// bodyInput returns the schema the request input name (fold) has in the
// body schema s: s itself under the name body when s is not an object,
// else the property of s (allOf parts included) of that name. Nil when s
// is nil or holds no such name.
func bodyInput(s *openapi3.Schema, name string) *openapi3.Schema {
	switch {
	case s == nil:
		return nil
	case s.Type != nil && !s.Type.Includes("object") && len(s.Properties) == 0:
		if fold(name) == "body" {
			return s
		}
		return nil
	default:
		return propNamed(allProps(s), name)
	}
}
