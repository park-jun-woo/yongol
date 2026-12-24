//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what schemaFindings — 테이블을 가리키는 스키마 하나의 속성마다 같은 이름의 열과 대조한다
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// schemaFindings compares every inline property of schema name (s) with
// the column of the same name of each table it names. Properties written
// as a $ref are not compared.
func schemaFindings(doc *openapi.Document, name string, s *openapi3.Schema, tables []schema.Table) []finding {
	var out []finding
	for _, prop := range sortedKeys(s.Properties) {
		p := s.Properties[prop]
		if p == nil || p.Ref != "" || p.Value == nil {
			continue
		}
		for _, t := range tables {
			c, ok := columnOf(t, prop)
			if f, bad := propFinding(doc, name, prop, p.Value, t, c); ok && bad {
				out = append(out, f)
			}
		}
	}
	return out
}
