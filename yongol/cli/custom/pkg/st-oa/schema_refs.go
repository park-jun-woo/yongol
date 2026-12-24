//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what schemaRefs — 계약 스키마 하나와 그 안(속성·항목)의 $ref 스키마를 적힌 순서로
package stoa

import "github.com/park-jun-woo/stml"

// schemaRefs lists s and every schema nested in it (properties in
// written order, items) that writes a $ref.
func schemaRefs(s *stml.Schema) []*stml.Schema {
	if s == nil {
		return nil
	}
	var out []*stml.Schema
	if s.Ref != "" {
		out = append(out, s)
	}
	for _, name := range s.Order {
		out = append(out, schemaRefs(s.Properties[name])...)
	}
	return append(out, schemaRefs(s.Items)...)
}
