//ff:func feature=external type=util control=sequence
//ff:what parameterSchema — 매개변수의 스키마(schema, 없으면 content의 JSON 미디어 스키마)
package external

import "github.com/getkin/kin-openapi/openapi3"

// parameterSchema is the schema of p: its schema, else the schema of its
// JSON content; nil when it has neither.
func parameterSchema(p *openapi3.Parameter) *openapi3.SchemaRef {
	if p.Schema != nil {
		return p.Schema
	}
	if m := jsonMedia(p.Content); m != nil {
		return m.Schema
	}
	return nil
}
