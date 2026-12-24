//ff:func feature=stoa type=util control=sequence
//ff:what fieldSchema — 스키마 자신(이름이 "")이나 그 맨 위 속성 하나의 스키마(모르면 nil)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// fieldSchema is s itself for name "", otherwise its top-level property
// name; nil when it is not found or not known.
func fieldSchema(s *openapi3.Schema, name string) *openapi3.Schema {
	if name == "" {
		return s
	}
	p, v := property(s, name)
	if v != found {
		return nil
	}
	return p
}
