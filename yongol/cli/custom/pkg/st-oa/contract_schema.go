//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what contractSchema — 계약 스키마(prop·이벤트)를 OpenAPI 스키마 꼴로 옮긴다($ref는 같은 app 문서에서 풀고, 없으면 nil)
package stoa

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// contractSchema turns a contract schema into an OpenAPI schema, so that
// props and events are compared with the same helpers as the document. A
// $ref is the schema of doc it names; nil when s is nil or the $ref is
// not in doc (STOAV-020 reports that).
func contractSchema(doc *openapi.Document, s *stml.Schema) *openapi3.Schema {
	if s == nil {
		return nil
	}
	if s.Ref != "" {
		r, _ := refSchema(doc, s.Ref)
		return r
	}
	out := &openapi3.Schema{Nullable: s.Nullable, Required: s.Required, Format: s.Format}
	if s.Type != "" {
		out.Type = &openapi3.Types{s.Type}
	}
	if s.Items != nil {
		out.Items = &openapi3.SchemaRef{Value: contractSchema(doc, s.Items)}
	}
	for _, name := range s.Order {
		if out.Properties == nil {
			out.Properties = openapi3.Schemas{}
		}
		out.Properties[name] = &openapi3.SchemaRef{Value: contractSchema(doc, s.Properties[name])}
	}
	return out
}
