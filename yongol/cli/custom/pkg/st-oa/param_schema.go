//ff:func feature=stoa type=util control=sequence
//ff:what paramSchema — 매개변수의 스키마(없거나 풀리지 않았으면 nil)
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// paramSchema is the schema of p; nil when p has none or it is unresolved.
func paramSchema(p *openapi3.Parameter) *openapi3.Schema {
	if p.Schema == nil {
		return nil
	}
	return p.Schema.Value
}
