//ff:func feature=oapg type=rule control=iteration dimension=2
//ff:what optionalFindings — 요청 본문 스키마의 선택 속성(readOnly 아님)마다 같은 이름 열이 값을 받아야 하면 진단을 만든다(OAPGV-002)
package oapg

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// optionalFindings checks body, the request body schema name of
// operation o, against tables: a property body does not require and does
// not mark readOnly, whose column of a table needs a value,
// is one finding. Properties written as a $ref are not checked.
func optionalFindings(o operation, name string, body *openapi3.Schema, tables []schema.Table) []finding {
	var out []finding
	for _, prop := range sortedKeys(body.Properties) {
		p := body.Properties[prop]
		if p == nil || p.Value == nil {
			continue
		}
		for _, t := range tables {
			c, ok := columnOf(t, prop)
			if !ok {
				continue
			}
			if needsValue(c, p, slices.Contains(body.Required, prop)) {
				out = append(out, finding{
					Pos:     propPos(o.Doc, p.Value),
					Message: "operation " + o.ID + " request body " + name + " leaves property " + prop + " optional, but column " + t.Name + "." + c.Name + " is NOT NULL without a DEFAULT",
					Advice:  "add " + prop + " to the required list of schema " + name + ", or give column " + t.Name + "." + c.Name + " a DEFAULT",
				})
			}
		}
	}
	return out
}
