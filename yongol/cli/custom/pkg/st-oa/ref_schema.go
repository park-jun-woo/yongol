//ff:func feature=stoa type=util control=sequence
//ff:what refSchema — 계약의 $ref("#/components/schemas/<Name>")가 가리키는 OpenAPI 스키마와 있는지
package stoa

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// schemaPrefix is the only $ref form a component contract may write.
const schemaPrefix = "#/components/schemas/"

// refSchema resolves a contract $ref against the components of doc. ok is
// false when the schema is not there (STOAV-020).
func refSchema(doc *openapi.Document, ref string) (*openapi3.Schema, bool) {
	name, ok := strings.CutPrefix(ref, schemaPrefix)
	if !ok || doc == nil || doc.T == nil || doc.T.Components == nil {
		return nil, false
	}
	s := doc.T.Components.Schemas[name]
	if s == nil {
		return nil, false
	}
	return s.Value, true
}
